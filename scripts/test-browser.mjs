// Local Chromium smoke test. Requires Playwright and a built cmd/nexusforge.
// PLAYWRIGHT_MODULE can override the default Node module name/path.
// CHROMIUM_EXECUTABLE can override Playwright's installed Chromium binary.
import assert from 'node:assert/strict';
import { spawn } from 'node:child_process';
import { createHash, randomBytes } from 'node:crypto';
import { once } from 'node:events';
import { mkdtemp, mkdir, readFile, rm, writeFile } from 'node:fs/promises';
import { createRequire } from 'node:module';
import { createServer } from 'node:net';
import { createServer as createHTTPServer } from 'node:http';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';
import { setTimeout as delay } from 'node:timers/promises';

const executable = process.argv[2];
if (!executable) throw new Error('Usage: node scripts/test-browser.mjs /path/to/nexusforge');
const { chromium } = createRequire(import.meta.url)(process.env.PLAYWRIGHT_MODULE || 'playwright');
const token = randomBytes(32).toString('hex');
const storage = await mkdtemp(join(tmpdir(), 'nexusforge-browser-'));

let app, browser, modelFixture;
async function stopApp(signal='SIGKILL') {
  if (!app || app.exitCode !== null || app.signalCode !== null || !app.pid) return;
  const exited = once(app, 'exit');
  app.kill(signal);
  const forced = signal==='SIGTERM' ? setTimeout(()=>app.kill('SIGKILL'),10000) : null;
  try {
    const [code,terminatingSignal]=await exited;
    if(signal==='SIGTERM')assert.deepEqual([code,terminatingSignal],[0,null],'Go must handle SIGTERM and exit cleanly');
  } finally {clearTimeout(forced);}
}

try {
  const reservation = createServer().listen(0, '127.0.0.1');
  await once(reservation, 'listening');
  const port = reservation.address().port;
  await new Promise((ok, reject) => reservation.close(error => error ? reject(error) : ok()));
  const origin = 'http://127.0.0.1:' + port;

  // A deterministic on-disk fixture checks the actual Go API and rendered
  // persisted state, not GitHub or the remote POST/save workflow.
  const blueprint = {
    source: 'fixture/source', target: 'fixture/target', category: 'event-stream-queue',
    revision: 'a'.repeat(40), status: 'investigation-required',
    evidence: [{ path: 'package.json', dependency: 'bullmq', category: 'event-stream-queue' }],
    prompt: 'Investigate the fixture queue integration.', steps: ['Inspect the pinned manifest.'],
  };
  const id = createHash('sha256').update([blueprint.source, blueprint.target, blueprint.revision, blueprint.category].join('\n')).digest('hex');
  await mkdir(join(storage, 'roadmap'), { mode: 0o700 });
  const taskPath = join(storage, 'roadmap', id + '.json');
  const taskJson = JSON.stringify({id, blueprint, created_at: '2026-01-01T00:00:00Z', status: 'planned'});
  await writeFile(taskPath, taskJson, { mode: 0o600 });

  async function startApp(accessToken = token, modelOrigin = 'http://127.0.0.1:1') {
    // Drop inherited credentials and proxy variables. Only the optional
    // loopback protocol fixture may receive a model request.
    app = spawn(resolve(executable), [], {
      env: {
        NEXUSFORGE_ADDR: '127.0.0.1:' + port, NEXUSFORGE_ACCESS_TOKEN: accessToken,
        NEXUSFORGE_ECOSYSTEM_DIR: storage, OLLAMA_BASE_URL: modelOrigin,
        OLLAMA_MODEL: 'local-browser-smoke',
      },
      stdio: 'ignore',
    });
    let launchError;
    app.once('error', error => { launchError = error; });
    for (let i = 0; i < 80; i++) {
      if (launchError) throw launchError;
      if (app.exitCode !== null || app.signalCode !== null) throw new Error('Local NexusForge terminated before health check');
      try {
        const response = await fetch(origin + '/healthz', { signal: AbortSignal.timeout(250) });
        if (response.ok && (await response.json()).status === 'ok') return;
      } catch {
        // Retry only until the isolated child has bound its port.
      }
      await delay(50);
    }
    throw new Error('Local NexusForge health check timed out');
  }

  await startApp();
  browser = await chromium.launch({
    ...(process.env.CHROMIUM_EXECUTABLE ? { executablePath: process.env.CHROMIUM_EXECUTABLE } : {}),
    args: ['--disable-background-networking'],
  });
  const context = await browser.newContext({ viewport: { width: 390, height: 844 }, isMobile: true, hasTouch: true });
  const outside = [];
  await context.route('**/*', route => {
    const url = new URL(route.request().url());
    if (url.origin === origin) return route.continue();
    outside.push(url.origin);
    return route.abort();
  });
  const page = await context.newPage();
  const errors = [];
  page.on('pageerror', error => errors.push(error.message));
  page.setDefaultTimeout(5000);
  assert.equal((await page.goto(origin)).status(), 200);
  const el = id => page.locator('#' + id);
  // Die UI versendet strenge CSP (`script-src` ohne `unsafe-eval`).
  // Playwrights waitForFunction wertet Prädikate im Seitenkontext aus und
  // scheidet unter dieser CSP aus; der Side-Status wird daher vom Knoten
  // aus über textContent abgefragt, ohne Funktionseinschleusung.
  const waitForText = async (locator, value, timeoutMs = 5000) => {
    const deadline = Date.now() + timeoutMs;
    let last = '';
    while (Date.now() < deadline) {
      last = await locator.textContent();
      if (last.includes(value)) return;
      await new Promise(resolve => setTimeout(resolve, 100));
    }
    throw new Error(`Status "${value}" nicht erreicht; zuletzt: ${JSON.stringify(last)}`);
  };
  const statusText = (id, value) => waitForText(el(id), value);

  async function clickApi(id, endpoint, expected) {
    const [response] = await Promise.all([
      page.waitForResponse(r => r.url() === origin + endpoint),
      el(id).click(),
    ]);
    assert.equal(response.status(), expected);
    return response.json();
  }

  await clickApi('connect', '/api/providers', 401);
  await statusText('status', 'Zugriff verweigert');
  await el('token').fill('incorrect-test-value');
  await clickApi('connect', '/api/providers', 401);
  await statusText('status', 'Zugriff verweigert');
  await el('token').fill(token);
  const providers = await clickApi('connect', '/api/providers', 200);
  assert.equal(providers.evidence, 'configuration_only');
  assert.equal(providers.configured_route_count, 1);
  assert.deepEqual(providers.providers.map(({ name, model }) => ({ name, model })), [
    { name: 'Ollama', model: 'local-browser-smoke' },
  ]);
  assert.doesNotMatch(JSON.stringify(providers), /127\.0\.0\.1|"endpoint"|"key"/);
  await statusText('status', 'Konfiguriert, noch nicht live geprüft');

  assert.equal(await page.getByRole('heading', { name: 'NexusForge', exact: true }).count(), 1);
  for (const width of [320, 390]) {
    await page.setViewportSize({ width, height: 844 });
    for (const [tab, panel] of [
      ['matchTab', 'matchPanel'], ['networkTab', 'networkPanel'], ['chatTab', 'chatPanel'], ['hubTab', 'projectHub'],
    ]) {
      await el(tab).click();
      assert.equal(await el(tab).getAttribute('aria-pressed'), 'true');
      assert.equal(await el(panel).isVisible(), true);
      const geometry = await page.evaluate(() => [window.innerWidth, document.documentElement.scrollWidth]);
      assert.deepEqual(geometry, [width, width], tab + ' must not produce horizontal overflow');
      const bounds = await el(tab).boundingBox();
      assert.ok(bounds && bounds.height >= 44 && bounds.width >= 44, tab + ' must keep a usable touch target');
    }
  }

  await el('matchTab').click();
  assert.equal((await clickApi('refreshRoadmap', '/api/ecosystem/roadmap', 200)).tasks[0].id, id);
  await statusText('roadmapStatus', '1 gespeicherte Aufgaben');
  await statusText('roadmapList', blueprint.revision);
  const exportReceipt=el('roadmapList').getByRole('button',{name:'Prüfbeleg als JSON speichern'});
  assert.equal(await exportReceipt.isVisible(),false);
  const unreadablePath=join(storage,'roadmap','b'.repeat(64)+'.json');
  await writeFile(unreadablePath,'{}',{mode:0o600});
  await clickApi('refreshRoadmap','/api/ecosystem/roadmap',503);
  await statusText('roadmapStatus','Letzter geladener Stand sichtbar');
  const lookup=page.waitForResponse(response=>response.url()===origin+'/api/ecosystem/roadmap/'+id&&response.request().method()==='GET');
  await el('roadmapList').getByRole('button',{name:'Speicherbeleg prüfen'}).click();
  assert.equal((await lookup).status(),200);
  await statusText('roadmapReceipt-'+id,'Speicherung bestätigt');
  assert.match(await el('roadmapReceipt-'+id).textContent(),/Keine Ausführung oder Live-Abnahme bestätigt/);
  const downloadWait=page.waitForEvent('download');
  await exportReceipt.click();
  const checkedDownload=await downloadWait;
  assert.equal(checkedDownload.suggestedFilename(),'nexusforge-beleg-'+id.slice(0,12)+'.json');
  const receiptJSON=JSON.parse(await readFile(await checkedDownload.path(),'utf8'));
  assert.deepEqual(receiptJSON,{schema:'nexusforge-roadmap-receipt/v1',id,status:'planned',
    created_at:'2026-01-01T00:00:00Z',source:blueprint.source,target:blueprint.target,
    category:blueprint.category,revision:blueprint.revision,evidence:'stored-task-only'});

  const receiptPath=origin+'/api/ecosystem/roadmap/'+id;
  for(const leave of [async()=>el('hubTab').click(),async()=>el('token').fill('changed-token')]){
    let release,done;
    const held=new Promise(resolve=>{release=resolve});
    const finishing=new Promise(resolve=>{done=resolve});
    const deliver=async route=>{try{await held;await route.fulfill({json:JSON.parse(taskJson)})}catch{}finally{done()}};
    await page.route(receiptPath,deliver);
    const started=page.waitForRequest(request=>request.url()===receiptPath);
    const aborted=page.waitForEvent('requestfailed',{predicate:request=>request.url()===receiptPath});
    try{
      await el('roadmapList').getByRole('button',{name:'Speicherbeleg prüfen'}).click();
      await started;
      await leave();
      await aborted;
    }finally{release();await finishing;await page.unroute(receiptPath,deliver)}
    await el('matchTab').click();
    assert.equal(await exportReceipt.isVisible(),false);
    assert.doesNotMatch(await el('roadmapList').textContent(),/Speicherung bestätigt|Prüfe einzelnen Beleg/);
  }
  await el('token').fill(token);
  await rm(unreadablePath);
  await clickApi('refreshRoadmap','/api/ecosystem/roadmap',200);
  await statusText('roadmapStatus','1 gespeicherte Aufgaben');
  const roadmapListUrl=origin+'/api/ecosystem/roadmap';
  async function expectRoadmapLoadAbort(interrupt){
    let release,done,sawRoute=false;
    const held=new Promise(resolve=>{release=resolve});
    const finished=new Promise(resolve=>{done=resolve});
    const block=async route=>{sawRoute=true;try{await held;await route.fulfill({json:{tasks:[]}})}catch{}finally{done()}};
    await page.route(roadmapListUrl,block);
    try{
      const started=page.waitForRequest(request=>request.url()===roadmapListUrl);
      await el('refreshRoadmap').click();
      await started;
      await statusText('roadmapStatus','Lade Aufgaben');
      assert.equal(await el('roadmapList').getAttribute('aria-busy'),'true');
      const aborted=page.waitForEvent('requestfailed',{predicate:request=>request.url()===roadmapListUrl});
      await interrupt();
      await aborted;
      await page.locator('#refreshRoadmap:enabled').waitFor({state:'attached'});
      assert.equal(await el('roadmapList').getAttribute('aria-busy'),null);
      assert.equal(await el('refreshRoadmap').isEnabled(),true);
    }finally{release();if(sawRoute)await finished;await page.unroute(roadmapListUrl,block)}
  }
  await expectRoadmapLoadAbort(()=>el('hubTab').click());
  await el('matchTab').click();
  await statusText('roadmapStatus','Abruf abgebrochen. Letzter geladener Stand sichtbar.');
  assert.equal(await el('roadmapList').locator('article').count(),1);
  await clickApi('refreshRoadmap','/api/ecosystem/roadmap',200);
  await el('roadmapList').getByRole('button',{name:'Gespeicherten Prompt öffnen'}).click();
  assert.equal(await el('exportPrompt').inputValue(),blueprint.prompt);
  await expectRoadmapLoadAbort(()=>el('token').fill('changed-list-token'));
  await statusText('roadmapStatus','Zugriff geändert');
  assert.equal(await el('roadmapList').locator('article').count(),0);
  assert.equal(await el('exportPrompt').inputValue(),'');
  assert.equal(await el('handoffChat').isEnabled(),false);
  await el('token').fill(token);
  await clickApi('refreshRoadmap','/api/ecosystem/roadmap',200);
  await page.clock.install();
  await expectRoadmapLoadAbort(()=>page.clock.fastForward(10001));
  await statusText('roadmapStatus','Zeitlimit beim Laden erreicht. Letzter geladener Stand sichtbar.');
  assert.equal(await el('roadmapList').locator('article').count(),1);
  await clickApi('refreshRoadmap','/api/ecosystem/roadmap',200);
  let unblockReceipt,finishReceipt,sawHeldReceipt=false;
  const receiptHeld=new Promise(resolve=>{unblockReceipt=resolve});
  const receiptFinished=new Promise(resolve=>{finishReceipt=resolve});
  const stallReceipt=async route=>{sawHeldReceipt=true;try{await receiptHeld;await route.fulfill({json:JSON.parse(taskJson)})}catch{}finally{finishReceipt()}};
  await page.route(receiptPath,stallReceipt);
  const timedReceiptButton=el('roadmapList').getByRole('button',{name:'Speicherbeleg prüfen'});
  try{
    const received=page.waitForRequest(request=>request.url()===receiptPath);
    await timedReceiptButton.click();
    await received;
    const aborted=page.waitForEvent('requestfailed',{predicate:request=>request.url()===receiptPath});
    await page.clock.fastForward(10001);
    await aborted;
    await statusText('roadmapReceipt-'+id,'Zeitlimit der Speicherprüfung erreicht. Kein Beleg.');
    assert.equal(await timedReceiptButton.isEnabled(),true);
    assert.equal(await exportReceipt.isVisible(),false);
    await statusText('roadmapStatus','1 gespeicherte Aufgaben');
  }finally{unblockReceipt();if(sawHeldReceipt)await receiptFinished;await page.unroute(receiptPath,stallReceipt)}
  await timedReceiptButton.click();
  await statusText('roadmapReceipt-'+id,'Speicherung bestätigt');
  assert.equal(await exportReceipt.isVisible(),true);
  async function refreshFromRoadmapFocus(){
    const reply=page.waitForResponse(response=>response.url()===roadmapListUrl);
    await el('refreshRoadmap').evaluate(e=>e.click());
    assert.equal((await reply).status(),200);
    await el('roadmapList').locator('article').first().waitFor({state:'visible'});
    await page.locator('#refreshRoadmap:enabled').waitFor({state:'attached'});
  }
  await el('roadmapVerify-'+id).focus();
  await refreshFromRoadmapFocus();
  assert.equal(await page.evaluate(()=>document.activeElement.id),'roadmapVerify-'+id);
  await el('roadmapSearch').focus();
  await refreshFromRoadmapFocus();
  assert.equal(await page.evaluate(()=>document.activeElement.id),'roadmapSearch');
  const secondBlueprint={...blueprint,target:'fixture/second'};
  const secondID=createHash('sha256').update([secondBlueprint.source,secondBlueprint.target,secondBlueprint.revision,secondBlueprint.category].join('\n')).digest('hex');
  const secondPath=join(storage,'roadmap',secondID+'.json');
  await writeFile(secondPath,JSON.stringify({...JSON.parse(taskJson),id:secondID,blueprint:secondBlueprint}),{mode:0o600});
  await clickApi('refreshRoadmap','/api/ecosystem/roadmap',200);
  const firstAccessibleCard=el('roadmapList').getByRole('article',{name:'fixture/source → fixture/target'});
  const secondAccessibleCard=el('roadmapList').getByRole('article',{name:'fixture/source → fixture/second'});
  assert.equal(await firstAccessibleCard.count(),1);
  assert.equal(await secondAccessibleCard.count(),1);
  const ariaDescription=await secondAccessibleCard.evaluate(article=>article.getAttribute('aria-describedby').split(' ')
    .map(id=>document.getElementById(id).textContent).join(' '));
  assert.match(ariaDescription,/planned · event-stream-queue/);
  assert.match(ariaDescription,new RegExp(blueprint.revision));
  const cardOf=taskID=>taskID===id?firstAccessibleCard:secondAccessibleCard;
  const firstCheck=cardOf(id).getByRole('button',{name:'Speicherbeleg prüfen'});
  let releaseFirst,finishFirst;
  const firstHeld=new Promise(resolve=>{releaseFirst=resolve});
  const firstFinished=new Promise(resolve=>{finishFirst=resolve});
  const slowFirst=async route=>{try{await firstHeld;await route.fulfill({json:JSON.parse(taskJson)})}catch{}finally{finishFirst()}};
  await page.route(receiptPath,slowFirst);
  const firstStarted=page.waitForRequest(request=>request.url()===receiptPath);
  const firstAborted=page.waitForEvent('requestfailed',{predicate:request=>request.url()===receiptPath});
  try{
    await firstCheck.click();
    await firstStarted;
    await cardOf(secondID).getByRole('button',{name:'Speicherbeleg prüfen'}).click();
    await firstAborted;
    await statusText('roadmapReceipt-'+id,'Prüfung abgebrochen. Kein Beleg.');
    await statusText('roadmapReceipt-'+secondID,'Speicherung bestätigt');
    assert.equal(await firstCheck.isEnabled(),true);
    assert.equal(await cardOf(id).getByRole('button',{name:'Prüfbeleg als JSON speichern'}).isVisible(),false);
    assert.equal(await cardOf(secondID).getByRole('button',{name:'Prüfbeleg als JSON speichern'}).isVisible(),true);
  }finally{releaseFirst();await firstFinished;await page.unroute(receiptPath,slowFirst);await rm(secondPath)}
  await clickApi('refreshRoadmap','/api/ecosystem/roadmap',200);
  await writeFile(taskPath, '{}');
  await clickApi('refreshRoadmap', '/api/ecosystem/roadmap', 503);
  await statusText('roadmapStatus', 'Letzter geladener Stand sichtbar');
  await statusText('roadmapList', blueprint.revision);
  const checkReceipt=el('roadmapList').getByRole('button',{name:'Speicherbeleg prüfen'});
  await checkReceipt.click();
  await statusText('roadmapReceipt-'+id,'Speicherprüfung derzeit nicht verfügbar. Kein Beleg.');
  assert.equal(await exportReceipt.isVisible(),false);
  assert.equal(await checkReceipt.isEnabled(),true);
  await rm(taskPath);
  await checkReceipt.click();
  await statusText('roadmapReceipt-'+id,'Auftrag nicht mehr im Speicher gefunden.');
  assert.equal(await exportReceipt.isVisible(),false);
  await writeFile(taskPath, taskJson);
  await writeFile(taskPath,JSON.stringify({...JSON.parse(taskJson),created_at:'2026-01-02T00:00:00Z'}));
  await checkReceipt.click();
  await statusText('roadmapReceipt-'+id,'Der Speicherstand hat sich geändert. Aufgaben erneut laden.');
  assert.equal(await exportReceipt.isVisible(),false);
  await clickApi('refreshRoadmap','/api/ecosystem/roadmap',200);
  await checkReceipt.click();
  await statusText('roadmapReceipt-'+id,'Speicherung bestätigt');
  assert.equal(await exportReceipt.isVisible(),true);
  const sameIDChanges=[
    {prompt:'A revised investigation prompt.'},
    {steps:['Do a different first step.']},
    {evidence:[{...blueprint.evidence[0],dependency:'different-queue'}]},
  ];
  for(const change of sameIDChanges){
    await writeFile(taskPath,taskJson);
    await clickApi('refreshRoadmap','/api/ecosystem/roadmap',200);
    await writeFile(taskPath,JSON.stringify({...JSON.parse(taskJson),blueprint:{...blueprint,...change}}));
    const requested=page.waitForResponse(response=>response.url()===receiptPath);
    await checkReceipt.click();
    assert.equal((await requested).status(),200);
    await statusText('roadmapReceipt-'+id,'Der Speicherstand hat sich geändert. Aufgaben erneut laden.');
    assert.equal(await exportReceipt.isVisible(),false);
    await clickApi('refreshRoadmap','/api/ecosystem/roadmap',200);
    await checkReceipt.click();
    await statusText('roadmapReceipt-'+id,'Speicherung bestätigt');
    assert.equal(await exportReceipt.isVisible(),true);
  }
  await writeFile(taskPath,taskJson);
  await clickApi('refreshRoadmap', '/api/ecosystem/roadmap', 200);
  await statusText('roadmapStatus', '1 gespeicherte Aufgaben');
  assert.equal(await el('roadmapList').locator('article').count(), 1);

  const selectedPrompt=el('roadmapList').getByRole('button',{name:'Gespeicherten Prompt öffnen'});
  for(const changedTask of [null,{...JSON.parse(taskJson),blueprint:{...blueprint,steps:['Updated steps from storage.']}}]){
    await selectedPrompt.click();
    assert.equal(await el('exportPrompt').inputValue(),blueprint.prompt);
    assert.equal(await el('handoffChat').isEnabled(),true);
    if(changedTask)await writeFile(taskPath,JSON.stringify(changedTask));
    else await rm(taskPath);
    const requested=page.waitForResponse(response=>response.url()===receiptPath);
    await checkReceipt.click();
    assert.equal((await requested).status(),changedTask?200:404);
    await el('exportStatus').filter({hasText:'Der gespeicherte Auftrag hat sich geändert oder fehlt'}).waitFor();
    assert.equal(await el('exportPrompt').inputValue(),'');
    assert.equal(await el('handoffChat').isEnabled(),false);
    assert.equal(await el('copyPrompt').isEnabled(),false);
    assert.equal(await exportReceipt.isVisible(),false);
    assert.equal(await selectedPrompt.getAttribute('aria-disabled'),'true');
    await selectedPrompt.focus();
    await page.keyboard.press('Enter');
    assert.equal(await el('exportPrompt').inputValue(),'');
    await el('roadmapSearch').fill('source');
    assert.equal(await selectedPrompt.getAttribute('aria-disabled'),'true');
    await el('roadmapSearch').fill('');
    await writeFile(taskPath,taskJson);
    await clickApi('refreshRoadmap','/api/ecosystem/roadmap',200);
    assert.equal(await selectedPrompt.getAttribute('aria-disabled'),null);
  }
  await selectedPrompt.click();
  await page.evaluate(()=>{
    Object.defineProperty(navigator,'clipboard',{configurable:true,value:{writeText(value){
      return new Promise((resolve,reject)=>{window.finishCopy={value,resolve,reject}});
    }}});
  });
  for(const fails of [false,true]){
    await el('copyPrompt').click();
    assert.equal(await page.evaluate(()=>window.finishCopy.value),blueprint.prompt);
    await writeFile(taskPath,JSON.stringify({...JSON.parse(taskJson),blueprint:{...blueprint,steps:['Different while copying.']}}));
    await clickApi('refreshRoadmap','/api/ecosystem/roadmap',200);
    await el('exportStatus').filter({hasText:'Der gespeicherte Auftrag hat sich geändert'}).waitFor();
    await el('roadmapSearch').focus();
    await page.evaluate(async reject=>{
      const copy=window.finishCopy;delete window.finishCopy;
      if(reject)copy.reject(new Error('Clipboard unavailable'));else copy.resolve();
      await Promise.resolve();
    },fails);
    assert.match(await el('exportStatus').textContent(),/Der gespeicherte Auftrag hat sich geändert/);
    assert.equal(await page.evaluate(()=>document.activeElement.id),'roadmapSearch');
    await writeFile(taskPath,taskJson);
    await clickApi('refreshRoadmap','/api/ecosystem/roadmap',200);
    await selectedPrompt.click();
  }
  await el('copyPrompt').click();
  await page.evaluate(()=>{window.finishCopy.reject(new Error('Clipboard unavailable'));delete window.finishCopy});
  await el('exportStatus').filter({hasText:'Markierten Text manuell kopieren'}).waitFor();
  assert.equal(await page.evaluate(()=>document.activeElement.id),'exportPrompt');
  await page.evaluate(()=>{delete navigator.clipboard});
  const invalidReceiptHeader=route=>route.continue({headers:{...route.request().headers(),'x-nexusforge-token':'invalid-local-test-token'}});
  await page.route(receiptPath,invalidReceiptHeader);
  try{
    await expectRoadmapLoadAbort(async()=>{
      await checkReceipt.focus();
      const denied=page.waitForResponse(response=>response.url()===receiptPath);
      await page.keyboard.press('Enter');
      assert.equal((await denied).status(),401);
    });
    await statusText('roadmapStatus','Zugriff verweigert');
    assert.equal(await page.evaluate(()=>document.activeElement.id),'token');
    assert.equal(await el('roadmapList').locator('article').count(),0);
    assert.equal(await el('exportPrompt').inputValue(),'');
    assert.equal(await el('handoffChat').isEnabled(),false);
  }finally{await page.unroute(receiptPath,invalidReceiptHeader)}
  await clickApi('refreshRoadmap','/api/ecosystem/roadmap',200);

  const openStoredPrompt=el('roadmapList').getByRole('button', { name: 'Gespeicherten Prompt öffnen' });
  await openStoredPrompt.focus();
  await page.keyboard.press('Enter');
  assert.equal(await page.evaluate(()=>document.activeElement.id),'exportPrompt');
  assert.equal(await el('exportPrompt').getAttribute('aria-describedby'),'exportOrigin exportStatus exportFreshness');
  await statusText('exportOrigin','Gespeicherter Auftrag: fixture/source → fixture/target.');
  assert.equal(await el('exportPrompt').inputValue(), blueprint.prompt);
  assert.equal(await el('prompt').inputValue(),'');
  await writeFile(taskPath,'{}');
  await clickApi('refreshRoadmap','/api/ecosystem/roadmap',503);
  await statusText('exportFreshness','Noch nicht erneut bestätigt');
  assert.equal(await el('exportFreshness').isVisible(),true);
  assert.equal(await el('exportPrompt').inputValue(),blueprint.prompt);
  await writeFile(taskPath,taskJson);
  await clickApi('refreshRoadmap','/api/ecosystem/roadmap',200);
  await el('exportFreshness').waitFor({state:'hidden'});
  assert.equal(await el('exportPrompt').inputValue(),blueprint.prompt);
  for(const change of sameIDChanges){
    await openStoredPrompt.click();
    assert.equal(await el('exportPrompt').inputValue(),blueprint.prompt);
    await writeFile(taskPath,JSON.stringify({...JSON.parse(taskJson),blueprint:{...blueprint,...change}}));
    await clickApi('refreshRoadmap','/api/ecosystem/roadmap',200);
    await el('exportStatus').filter({hasText:'Der gespeicherte Auftrag hat sich geändert'}).waitFor();
    assert.equal(await el('exportPrompt').inputValue(),'');
    assert.equal(await el('handoffChat').isEnabled(),false);
    assert.equal(await el('copyPrompt').isEnabled(),false);
    assert.equal(await el('prompt').inputValue(),'');
    await writeFile(taskPath,taskJson);
    await clickApi('refreshRoadmap','/api/ecosystem/roadmap',200);
  }
  await openStoredPrompt.click();
  await el('handoffChat').click();
  assert.equal(await el('chatTab').getAttribute('aria-pressed'), 'true');
  assert.equal(await el('prompt').inputValue(), blueprint.prompt);
  assert.equal(await el('history').textContent(), '');

  await stopApp();
  await startApp();
  await page.reload();
  await el('matchTab').click();
  assert.equal((await clickApi('refreshRoadmap', '/api/ecosystem/roadmap', 200)).tasks[0].id, id);
  await statusText('roadmapStatus', '1 gespeicherte Aufgaben');
  const extraPaths=[];
  for(let i=0;i<24;i++){
    const change={...blueprint,target:'fixture/roadmap-'+i,prompt:'Pinned fixture road item '+i};
    const taskId=createHash('sha256').update([change.source,change.target,change.revision,change.category].join('\n')).digest('hex');
    const path=join(storage,'roadmap',taskId+'.json');
    extraPaths.push(path);
    await writeFile(path,JSON.stringify({id:taskId,blueprint:change,status:'planned',
      created_at:new Date(Date.UTC(2026,0,i+2)).toISOString()}),{mode:0o600});
  }
  await clickApi('refreshRoadmap','/api/ecosystem/roadmap',200);
  await statusText('roadmapPageStatus','Aufgaben 1–20 von 25');
  assert.equal(await el('roadmapList').locator('article').count(),20);
  await el('roadmapNext').click();
  await statusText('roadmapPageStatus','Aufgaben 21–25 von 25');
  assert.equal(await el('roadmapList').locator('strong').first().evaluate(e=>e===document.activeElement),true);
  await el('roadmapSearch').fill('  FIXTURE/TARGET  ');
  await statusText('roadmapPageStatus','Aufgaben 1–1 von 1');
  await el('roadmapList').getByRole('button',{name:'Gespeicherten Prompt öffnen'}).click();
  assert.equal(await el('exportPrompt').inputValue(),blueprint.prompt);
  await el('roadmapSearch').fill('not-in-roadmap');
  await statusText('roadmapPageStatus','Keine Aufgaben entsprechen der Suche');
  assert.equal(await el('roadmapList').locator('article').count(),0);
  await el('roadmapSearch').fill('');
  await Promise.all(extraPaths.map(path=>rm(path)));
  await clickApi('refreshRoadmap','/api/ecosystem/roadmap',200);
  await statusText('roadmapStatus','1 gespeicherte Aufgaben');
  console.log('PASS Chromium localhost: real roadmap is searchable across pages, with at most 20 cards');
  const savedTask=JSON.parse(taskJson), poison={...savedTask,id:'b'.repeat(64),created_at:'invalid date',
    blueprint:{...blueprint,target:'fixture/not-a-real-record'}};
  const invalidList=url=>url.origin===origin&&url.pathname==='/api/ecosystem/roadmap';
  let taskFixture=[savedTask,poison];
  await page.route(invalidList,route=>route.fulfill({json:{tasks:taskFixture}}));
  for(const tasks of [taskFixture,[savedTask,savedTask],
      [savedTask,{...poison,created_at:'2026-02-30T12:00:00Z'}],
      [savedTask,{...poison,created_at:'2026-02-03 12:00:00'}],
      [savedTask,{...poison,created_at:savedTask.created_at,
      blueprint:{...poison.blueprint,revision:'unpinned'}}]]){
    taskFixture=tasks;
    await clickApi('refreshRoadmap','/api/ecosystem/roadmap',200);
    await statusText('roadmapStatus','Letzter geladener Stand sichtbar');
    assert.equal(await el('roadmapList').locator('article').count(),1);
    assert.doesNotMatch(await el('roadmapList').textContent(),/not-a-real-record/);
  }
  await page.unroute(invalidList);
  await clickApi('refreshRoadmap','/api/ecosystem/roadmap',200);
  await statusText('roadmapStatus','1 gespeicherte Aufgaben');
  console.log('PASS Chromium localhost: malformed HTTP 200 roadmap lists never replace good cached state');


  // Explicit local HTTP fixtures for GitHub candidate and POST responses;
  // the failed refresh below still comes from the real Go storage handler.
  const repositoriesPath = origin + '/api/ecosystem/repositories';
  const candidatesPath = url => url.origin === origin && url.pathname === '/api/ecosystem/candidates';
  const roadmapPath = origin + '/api/ecosystem/roadmap';
  let inventoryStatus=200;
  const healthyInventory={
    repositories: [{id: 1, full_name: blueprint.source, language:'Go'}, {id: 2, full_name: blueprint.target, language:'Go'},
      ...Array.from({length:199},(_,i)=>({id:i+3,full_name:'fixture/repo-'+(i+3),language:'Go',default_branch:i===198?'release-rare':'main'}))],
    retrieved_at: '2026-01-01T00:00:00Z',
  };
  let inventoryBody=healthyInventory, inventoryError={error:'inventory fixture unavailable'};
  await page.route(repositoriesPath,route=>route.fulfill({status:inventoryStatus,
    json:inventoryStatus===200?inventoryBody:inventoryError}));
  let candidateRequests=0;
  const acceptedCandidates={candidates:[blueprint],manifest_found:true,revision:blueprint.revision};
  let candidatesBody=acceptedCandidates;
  await page.route(candidatesPath, route=>{
    candidateRequests++;
    return route.fulfill({json:candidatesBody});
  });
  let postStatus = 200, postBody = JSON.parse(taskJson), posts = 0, listGets=0, heldPost=null;
  await page.route(roadmapPath, async route => {
    if (route.request().method() !== 'POST') {listGets++;return route.fallback()}
    posts++;
    assert.deepEqual(route.request().postDataJSON(), {
      source: blueprint.source, target: blueprint.target, need: blueprint.category, revision: blueprint.revision,
    });
    if(heldPost)await heldPost;
    await route.fulfill({status: postStatus, json: postBody});
  });
  await el('hubTab').click();
  await clickApi('syncRepos', '/api/ecosystem/repositories', 200);
  await statusText('inventoryStatus', '201 Repositories');
  let releaseInventoryDeadline,finishInventoryDeadline,seenInventoryDeadline=false;
  const inventoryDeadlineHold=new Promise(resolve=>{releaseInventoryDeadline=resolve});
  const inventoryDeadlineDone=new Promise(resolve=>{finishInventoryDeadline=resolve});
  const slowInventory=async route=>{
    seenInventoryDeadline=true;
    await inventoryDeadlineHold;
    try{await route.fulfill({json:healthyInventory})}catch{}
    finally{finishInventoryDeadline()}
  };
  await page.route(repositoriesPath,slowInventory);
  await page.clock.pauseAt((await page.evaluate(()=>Date.now()))+1000);
  try{
    const pending=page.waitForRequest(request=>request.url()===repositoriesPath);
    const aborted=page.waitForEvent('requestfailed',{predicate:request=>request.url()===repositoriesPath});
    await el('syncRepos').evaluate(button=>button.click());
    await pending;
    await page.clock.runFor(34999);
    assert.equal(await el('syncRepos').isDisabled(),true);
    await page.clock.runFor(1);
    await aborted;
    await el('inventoryStatus').filter({hasText:'Zeitlimit der Projektliste erreicht. Letzter geladener Stand sichtbar'}).waitFor();
    assert.equal(await el('syncRepos').isEnabled(),true);
    assert.equal(await el('repoList').locator('article').count(),50);
  }finally{releaseInventoryDeadline();if(seenInventoryDeadline)await inventoryDeadlineDone;await page.unroute(repositoriesPath,slowInventory);await page.clock.resume()}
  await clickApi('syncRepos','/api/ecosystem/repositories',200);
  await el('inventoryStatus').filter({hasText:'201 Repositories'}).waitFor();
  inventoryStatus=502;
  await clickApi('syncRepos', '/api/ecosystem/repositories', 502);
  await statusText('inventoryStatus','Letzter geladener Stand sichtbar');
  assert.equal(await el('repoList').locator('article').count(),50);
  assert.equal(await el('syncRepos').isEnabled(),true);
  inventoryStatus=200;
  const r0=healthyInventory.repositories[0];
  for(const invalid of [{...healthyInventory,retrieved_at:'unparseable'},
      {...healthyInventory,repositories:[r0,{...r0,full_name:'fixture/different'}]},
      {...healthyInventory,repositories:[r0,{...r0,id:999,full_name:r0.full_name.toUpperCase()}]}]){
    inventoryBody=invalid;
    await clickApi('syncRepos','/api/ecosystem/repositories',200);
    await statusText('inventoryStatus','Ungültige Projektliste. Letzter geladener Stand sichtbar');
    assert.equal(await el('repoList').locator('article').count(),50);
  }
  inventoryBody=healthyInventory;
  await clickApi('syncRepos', '/api/ecosystem/repositories', 200);
  await statusText('inventoryStatus','201 Repositories');
  assert.equal(await el('repoList').locator('article').count(),50);
  inventoryStatus=502;
  inventoryError={code:'github_token_rejected',error:'private upstream detail'};
  await clickApi('syncRepos','/api/ecosystem/repositories',502);
  await statusText('inventoryStatus','Der NexusForge-Server-Token wurde akzeptiert.');
  assert.equal(await el('repoList').locator('article').count(),0);
  assert.equal((await el('inventoryStatus').textContent()).includes('private upstream detail'),false);
  inventoryStatus=200;
  inventoryBody=healthyInventory;
  await clickApi('syncRepos','/api/ecosystem/repositories',200);
  await statusText('inventoryStatus','201 Repositories');
  console.log('PASS Chromium localhost: inventory keeps rows on transient errors, clears them on GitHub credential rejection, and recovers (HTTP fixtures)');
  // The Orbit Atlas list opens only the selected real repository and
  // prepares the existing Match form without submitting a job.
  const orbitRows=el('repoList').locator('article');
  assert.equal(await orbitRows.locator('details[open]').count(),1);
  const orbitSecond=orbitRows.nth(1);
  const orbitTarget=await orbitSecond.locator('strong').textContent();
  await orbitSecond.locator('summary').focus();
  await page.keyboard.press('Enter');
  assert.equal(await orbitRows.locator('details[open]').count(),1);
  await orbitSecond.getByText('Nicht nachgewiesen',{exact:true}).waitFor();
  const orbitDraft=el('orbitPrepare');
  const orbitSize=await orbitDraft.boundingBox();
  assert.ok(orbitSize && orbitSize.height>=48,'Orbit CTA remains thumb-size');
  const orbitRequests=candidateRequests;
  await orbitDraft.click();
  assert.equal(await el('matchTarget').inputValue(),orbitTarget);
  assert.equal(await el('matchSource').evaluate(e=>e===document.activeElement),true);
  assert.equal(candidateRequests,orbitRequests);
  await el('hubTab').click();
  console.log('PASS Orbit Atlas: accordion keyboard selection, honest status and read-only job preparation');
  // The actual Go response must contain the vector and stylesheet. These
  // checks cover layout mechanics, not the appearance of an Android WebView.
  assert.equal(await page.locator('.atlasArt').getAttribute('aria-hidden'),'true');
  assert.equal(await page.locator('.atlasArt path').count() >= 12,true);
  const dockButtons=page.locator('.tabs button');
  for (const [width,height,rootSize] of [[320,760,16],[390,844,16],[844,390,16],[320,760,24]]) {
    await page.setViewportSize({width,height});
    await page.evaluate(size => { document.documentElement.style.fontSize=size+'px'; },rootSize);
    const geometry=await page.evaluate(() => ({
      width:innerWidth, scroll:document.documentElement.scrollWidth,
      nav:[...document.querySelectorAll('.tabs button')].map(e=>{
        const r=e.getBoundingClientRect();return [r.width,r.height,e.clientWidth,e.scrollWidth];
      })
    }));
    assert.equal(geometry.scroll,geometry.width,`Orbit layout at ${width}px, ${rootSize}px text`);
    for(const [w,h,client,scroll] of geometry.nav){
      assert.ok(w>=48 && h>=48,'navigation controls are at least 48×48 CSS px');
      assert.ok(scroll<=client,'navigation labels wrap without overflow');
    }
    await dockButtons.first().focus();
    await page.keyboard.press('Tab');
    assert.equal(await dockButtons.nth(1).evaluate(e=>e===document.activeElement && getComputedStyle(e).outlineStyle==='solid'),true);
  }
  await page.evaluate(()=>{document.documentElement.style.fontSize=''});
  await page.setViewportSize({width:390,height:844});
  await page.emulateMedia({reducedMotion:'reduce'});
  assert.equal(await page.locator('.atlasArt').evaluate(e=>getComputedStyle(e).animationName),'none');
  await page.emulateMedia({reducedMotion:'no-preference'});
  function luminance(rgb) {
    return rgb.match(/\d+/g).slice(0,3).map(Number).map(c=>c/255)
      .map(c=>c<=.04045?c/12.92:((c+.055)/1.055)**2.4)
      .reduce((v,c,i)=>v+c*[.2126,.7152,.0722][i],0);
  }
  for(const [fg,bg] of await page.evaluate(()=>{
    const pair=(fg,bg)=>[getComputedStyle(document.querySelector(fg)).color,getComputedStyle(document.querySelector(bg)).backgroundColor];
    return [
      pair('.tabs [aria-pressed=true]','.tabs [aria-pressed=true]'),
      pair('.tabs [aria-pressed=false]','.orbitDock'),
      pair('.orbitRepo details[open] .atlasRepoMeta','.orbitRepo details[open]'),
      pair('#orbitPrepare','#orbitPrepare'),
    ];
  })){
    const [dark,light]=[luminance(fg),luminance(bg)].sort((a,b)=>a-b);
    assert.ok((light+.05)/(dark+.05)>=4.5,`contrast ${fg} on ${bg}`);
  }
  if(process.env.ATLAS_SCREENSHOT){
    const access=el('orbitAccess');
    const wasOpen=await access.evaluate(e=>e.open);
    if(wasOpen)await access.locator('summary').click();
    const firstProject=el('repoList').locator('summary').first();
    if(!await firstProject.evaluate(e=>e.parentElement.open))await firstProject.click();
    await page.evaluate(()=>window.scrollTo(0,0));
    await page.screenshot({path:process.env.ATLAS_SCREENSHOT,animations:'disabled'});
    if(wasOpen)await access.locator('summary').click();
  }
  console.log('PASS Orbit Atlas visual gates: 320px, 390px, landscape, enlarged text, focus, touch targets, contrast and reduced motion');
  await statusText('repoPageStatus','Projekte 1–50 von 201');
  for(let i=0;i<4;i++)await el('repoNext').click();
  await statusText('repoPageStatus','Projekte 201–201 von 201');
  const lastHubTitle=el('repoList').locator('strong');
  assert.equal(await lastHubTitle.textContent(),'fixture/repo-201');
  assert.equal(await lastHubTitle.evaluate(e=>document.activeElement===e),true);
  assert.equal(await el('repoNext').isDisabled(),true);
  await el('repoPrevious').click();
  await statusText('repoPageStatus','Projekte 151–200 von 201');
  await el('repoSearch').fill('release-rare');
  await statusText('repoPageStatus','Projekte 1–1 von 1');
  assert.equal(await lastHubTitle.textContent(),'fixture/repo-201');
  await el('repoSearch').fill('');
  await statusText('repoPageStatus','Projekte 1–50 von 201');
  console.log('PASS Chromium localhost: Hub only renders 50 cards per page; search sees beyond the first page');

  await el('networkTab').click();
  const graphSource=el('networkCanvas').getByRole('button',{name:blueprint.source});
  const graphTarget=el('networkCanvas').getByRole('button',{name:blueprint.target});
  await graphSource.focus();
  await page.keyboard.press('Enter');
  assert.equal(await graphSource.getAttribute('aria-pressed'),'true');
  assert.equal(await graphSource.evaluate(e=>document.activeElement===e),true);
  await page.keyboard.press('Tab');
  assert.equal(await graphTarget.evaluate(e=>document.activeElement===e),true);
  await page.keyboard.press('Space');
  await statusText('networkName',blueprint.target);
  assert.equal(await graphTarget.getAttribute('aria-pressed'),'true');
  assert.equal(await graphTarget.evaluate(e=>document.activeElement===e),true);
  await el('networkListToggle').click();
  const listSource=el('networkList').getByRole('button',{name:blueprint.source});
  await listSource.focus();
  await page.keyboard.press('Enter');
  await statusText('networkName',blueprint.source);
  assert.equal(await listSource.evaluate(e=>document.activeElement===e),true);
  console.log('PASS Chromium localhost: project graph and list retain keyboard focus and expose selection');
  await statusText('networkStatus','Projekte 1–50 von 201');
  assert.equal(await el('networkCanvas').locator('g[role=button]').count(),200);
  assert.equal(await el('networkList').getByRole('button').count(),50);
  for(let i=0;i<4;i++)await el('networkNext').click();
  await statusText('networkStatus','Projekte 201–201 von 201');
  const lastRepo=el('networkList').getByRole('button',{name:'fixture/repo-201'});
  assert.equal(await lastRepo.evaluate(e=>document.activeElement===e),true);
  assert.equal(await el('networkNext').isDisabled(),true);
  await lastRepo.click();
  await statusText('networkName','fixture/repo-201');
  await el('networkPrevious').click();
  await statusText('networkStatus','Projekte 151–200 von 201');
  await el('networkLanguage').selectOption('Go');
  await statusText('networkStatus','Projekte 1–50 von 201');
  console.log('PASS Chromium localhost: list reaches project 201 and resets on language change while diagram stays capped');
  await el('networkSearch').fill('   RELEASE-RARE   ');
  await statusText('networkStatus','Projekte 1–1 von 1');
  assert.equal(await lastRepo.isVisible(),true);
  await el('networkListToggle').click();
  await statusText('networkStatus','1 von 1 Projekten im Diagramm');
  const searchedNode=el('networkCanvas').getByRole('button',{name:'fixture/repo-201'});
  assert.equal(await searchedNode.count(),1);
  await searchedNode.focus();
  await page.keyboard.press('Enter');
  await statusText('networkName','fixture/repo-201');
  await el('networkSearch').fill('not-in-fixture');
  await statusText('networkStatus','Keine Projekte entsprechen');
  assert.equal(await el('networkCanvas').locator('g[role=button]').count(),0);
  assert.equal(await el('networkDetail').isVisible(),false);
  await el('resetNetwork').click();
  assert.equal(await el('networkSearch').inputValue(),'');
  await statusText('networkStatus','200 von 201 Projekten im Diagramm');
  console.log('PASS Chromium localhost: local project search runs before graph cap, combines with language and resets cleanly');
  const scanPath = url => url.origin===origin && url.pathname==='/api/ecosystem/scan';
  const inspectRepo='fixture/repo-201';
  await page.route(scanPath, route => {
    assert.equal(new URL(route.request().url()).searchParams.get('repository'),inspectRepo);
    return route.fulfill({ json: { repository:inspectRepo, revision:blueprint.revision,
      manifest_found:true, analysis:{stack:['JavaScript'],evidence:blueprint.evidence} } });
  });
  await el('networkSearch').fill(inspectRepo);
  await searchedNode.focus();
  await page.keyboard.press('Enter');
  await el('networkInspect').focus();
  await page.keyboard.press('Enter');
  assert.equal(await el('hubTab').getAttribute('aria-pressed'),'true');
  await statusText('scanStatus',inspectRepo+' · '+blueprint.revision);
  assert.equal(await el('scanHeading').evaluate(e=>{
    const rect=e.getBoundingClientRect();
    return document.activeElement===e && rect.top>=0 && rect.bottom<=window.innerHeight;
  }),true);
  await statusText('scanResult','package.json');
  await page.unroute(scanPath);
  console.log('PASS Chromium localhost: graph opens selected manifest at the focused, visible heading (HTTP fixture)');
  let releaseOldScan, oldHandlerDone;
  const oldScanHold = new Promise(resolve=>{releaseOldScan=resolve});
  const oldHandler = new Promise(resolve=>{oldHandlerDone=resolve});
  await page.route(scanPath, async route=>{
    const repo=new URL(route.request().url()).searchParams.get('repository');
    if(repo===blueprint.source){
      await oldScanHold;
      try{await route.fulfill({json:{repository:repo,revision:blueprint.revision,manifest_found:false}})}
      catch{/* Chromium already cancelled the superseded request. */}
      finally{oldHandlerDone()}
      return;
    }
    assert.equal(repo,blueprint.target);
    return route.fulfill({json:{repository:repo,revision:blueprint.revision,manifest_found:true,analysis:{stack:['JavaScript'],evidence:blueprint.evidence}}});
  });
  const scansFor = (request,name) => new URL(request.url()).searchParams.get('repository')===name;
  const firstScan = page.waitForRequest(request=>scansFor(request,blueprint.source));
  const firstScanCanceled = page.waitForEvent('requestfailed',{predicate:request=>scansFor(request,blueprint.source)});
  try{
    await el('repoSearch').fill(blueprint.source);
    await el('repoList').getByRole('button',{name:'Manifest analysieren'}).click();
    await firstScan;
    await statusText('scanStatus','Analysiere '+blueprint.source);
    assert.equal(await page.getByRole('region',{name:'Ergebnisse der Manifest-Analyse'}).getAttribute('aria-busy'),'true');
    await el('networkTab').click();
    await firstScanCanceled;
    await el('hubTab').click();
    await el('scanStatus').filter({hasText:'beim Tabwechsel abgebrochen'}).waitFor();
    assert.equal(await el('scanResult').getAttribute('aria-busy'),'false');
    assert.equal(await el('scanResult').textContent(),'');
    await el('networkTab').click();
    await el('networkSearch').fill(blueprint.target);
    await el('networkCanvas').getByRole('button',{name:blueprint.target}).focus();
    await page.keyboard.press('Enter');
    await el('networkInspect').click();
    await statusText('scanStatus',blueprint.target+' · '+blueprint.revision);
  }finally{releaseOldScan()}
  await oldHandler;
  assert.match(await el('scanStatus').textContent(),new RegExp(blueprint.target));
  await page.unroute(scanPath);
  console.log('PASS Chromium localhost: leaving Hub cancels scan A before selection B and preserves B evidence (HTTP fixture)');
  await statusText('scanResult','Erkannter Stack: JavaScript');
  assert.match(await el('scanResult').getByRole('listitem').textContent(),/bullmq.*package.json/);
  await el('matchTab').click();
  await el('matchTarget').selectOption(blueprint.target); // must be cleared when this becomes the source
  await el('hubTab').click();
  await el('scanResult').getByRole('button',{name:'Queues und Streams untersuchen'}).click();
  assert.equal(await el('matchTab').getAttribute('aria-pressed'),'true');
  assert.equal(await el('matchSource').inputValue(),blueprint.target);
  assert.equal(await el('matchNeed').inputValue(),blueprint.category);
  assert.equal(await el('matchTarget').inputValue(),'');
  assert.equal(await el('matchTarget').evaluate(e=>e===document.activeElement),true);
  assert.equal(candidateRequests,0);
  await el('hubTab').click();
  console.log('PASS Chromium localhost: manifest prepares an editable candidate draft without issuing a request');
  let snapshot={repository:blueprint.target,revision:blueprint.revision,manifest_found:true,analysis:{stack:['JavaScript'],evidence:[]}};
  await page.route(scanPath,route=>route.fulfill({json:snapshot}));
  await el('repoSearch').fill(blueprint.target);
  const analyze=el('repoList').getByRole('button',{name:'Manifest analysieren'});
  await analyze.click();
  await statusText('scanResult','keine Abhängigkeiten für bekannte Fähigkeiten');
  snapshot={repository:blueprint.target,revision:blueprint.revision,manifest_found:false};
  await analyze.click();
  await statusText('scanResult','Datei fehlt oder der Zugriff ist nicht möglich');
  snapshot={repository:blueprint.source,revision:blueprint.revision,manifest_found:true,analysis:{stack:['JavaScript'],evidence:blueprint.evidence}};
  await analyze.click();
  await statusText('scanStatus','Ungültige Manifest-Antwort');
  assert.equal(await el('scanResult').textContent(),'');
  let releaseScanDeadline,finishScanDeadline,seenScanDeadline=false;
  const scanDeadlineHold=new Promise(resolve=>{releaseScanDeadline=resolve});
  const scanDeadlineDone=new Promise(resolve=>{finishScanDeadline=resolve});
  const slowScan=async route=>{
    seenScanDeadline=true;
    await scanDeadlineHold;
    try{await route.fulfill({json:snapshot})}catch{}
    finally{finishScanDeadline()}
  };
  await page.route(scanPath,slowScan);
  await page.clock.pauseAt((await page.evaluate(()=>Date.now()))+1000);
  try{
    const pending=page.waitForRequest(request=>scansFor(request,blueprint.target));
    const aborted=page.waitForEvent('requestfailed',{predicate:request=>scansFor(request,blueprint.target)});
    await analyze.evaluate(button=>button.click());
    await pending;
    await page.clock.runFor(9999);
    assert.match(await el('scanStatus').textContent(),/Analysiere/);
    await page.clock.runFor(1);
    await aborted;
    await el('scanStatus').filter({hasText:'Zeitlimit der Manifest-Analyse erreicht'}).waitFor();
    assert.equal(await el('scanResult').getAttribute('aria-busy'),'false');
    assert.equal(await el('scanResult').textContent(),'');
  }finally{releaseScanDeadline();if(seenScanDeadline)await scanDeadlineDone;await page.unroute(scanPath,slowScan);await page.clock.resume()}
  snapshot={repository:blueprint.target,revision:blueprint.revision,manifest_found:true,analysis:{stack:['JavaScript'],evidence:[]}};
  await analyze.click();
  await el('scanResult').filter({hasText:'Erkannter Stack: JavaScript'}).waitFor();
  assert.equal(await el('scanResult').getAttribute('aria-busy'),'false');
  await page.unroute(scanPath);
  console.log('PASS Chromium localhost: manifest evidence, unmapped, missing and mismatched responses remain distinct (HTTP fixtures)');




  await el('matchTab').click();
  await el('matchSource').selectOption(blueprint.source);
  await el('matchTarget').selectOption(blueprint.target);
  let releaseCandidate, oldCandidateDone;
  const candidateHold=new Promise(resolve=>{releaseCandidate=resolve});
  const oldCandidate=new Promise(resolve=>{oldCandidateDone=resolve});
  const candidateNeed='tool-integration';
  const needOf=request=>new URL(request.url()).searchParams.get('need');
  const delayedCandidate=async route=>{
    if(needOf(route.request())!==candidateNeed)return route.fallback();
    await candidateHold;
    try{await route.fulfill({json:{candidates:[],manifest_found:false}})}
    catch{/* Request aborted by the browser. */}
    finally{oldCandidateDone()}
  };
  await page.route(candidatesPath,delayedCandidate);
  assert.equal(await page.getByRole('region',{name:'Ergebnisse der Kandidatenanalyse'}).getAttribute('id'),'matchResults');
  assert.equal(await el('findMatches').getAttribute('aria-describedby'),'matchStatus');
  await el('matchNeed').selectOption(candidateNeed);
  const oldSent=page.waitForRequest(request=>needOf(request)===candidateNeed);
  const oldCanceled=page.waitForEvent('requestfailed',{predicate:request=>needOf(request)===candidateNeed});
  try{
    await el('findMatches').click();
    await oldSent;
    assert.equal(await el('findMatches').isDisabled(),true);
    assert.equal(await el('matchResults').getAttribute('aria-busy'),'true');
    await el('matchNeed').selectOption(blueprint.category);
    await oldCanceled;
    assert.equal(await el('findMatches').isEnabled(),true);
    assert.equal(await el('matchResults').getAttribute('aria-busy'),'false');
    await el('findMatches').click();
    await statusText('matchStatus','1 Untersuchungskandidat');
  }finally{releaseCandidate()}
  await oldCandidate;
  await page.unroute(candidatesPath,delayedCandidate);
  await statusText('matchStatus','1 Untersuchungskandidat');
  assert.equal(await el('matchResults').getAttribute('aria-busy'),'false');
  console.log('PASS Chromium localhost: changing the integration need cancels the stale candidate request');
  for(const changed of [{source:'fixture/other'},{target:blueprint.source},{category:'tool-integration'},
      {revision:'c'.repeat(40)},{evidence:[{...blueprint.evidence[0],category:'tool-integration'}]}]){
    candidatesBody={...acceptedCandidates,candidates:[{...blueprint,...changed}]};
    await el('findMatches').click();
    await statusText('matchStatus','Ungültige Kandidatenantwort');
    assert.equal(await el('matchResults').locator('article').count(),0);
    assert.equal(await el('exportPrompt').inputValue(),blueprint.prompt);
    assert.match(await el('exportOrigin').textContent(),/Gespeicherter Auftrag/);
  }
  candidatesBody={...acceptedCandidates,candidates:[]};
  await el('findMatches').click();
  await statusText('matchStatus','kein Hinweis für diesen Bedarf');
  candidatesBody=acceptedCandidates;
  await el('findMatches').click();
  await statusText('matchStatus','1 Untersuchungskandidat');
  console.log('PASS Chromium localhost: candidates must match requested repositories, category and pinned revision (HTTP fixtures)');
  const matchDraft=el('matchResults').getByRole('button',{name:'Prompt übernehmen'});
  await el('roadmapList').getByRole('button',{name:'Gespeicherten Prompt öffnen'}).click();
  await el('exportOrigin').filter({hasText:'Gespeicherter Auftrag:'}).waitFor();
  await el('matchTarget').selectOption('');
  assert.equal(await matchDraft.count(),0);
  assert.equal(await el('exportPrompt').inputValue(),blueprint.prompt);
  await el('findMatches').click();
  await el('matchStatus').filter({hasText:'Wähle zwei unterschiedliche Projekte.'}).waitFor();
  assert.equal(await el('exportPrompt').inputValue(),blueprint.prompt);
  assert.equal(await el('handoffChat').isEnabled(),true);
  await el('matchTarget').selectOption(blueprint.target);
  await el('findMatches').click();
  await el('matchStatus').filter({hasText:'1 Untersuchungskandidat'}).waitFor();
  assert.match(await el('exportOrigin').textContent(),/Gespeicherter Auftrag/);
  assert.equal(await el('prompt').inputValue(),'');
  let releaseTimeout,settledTimeout;
  const heldTimeout=new Promise(resolve=>{releaseTimeout=resolve});
  const routeSettled=new Promise(resolve=>{settledTimeout=resolve});
  let reachedTimeoutRoute=false;
  const slowCandidate=async route=>{
    reachedTimeoutRoute=true;
    await heldTimeout;
    try{await route.fulfill({json:acceptedCandidates})}catch{}
    finally{settledTimeout()}
  };
  await page.route(candidatesPath,slowCandidate);
  await page.clock.pauseAt((await page.evaluate(()=>Date.now()))+1000);
  try{
    const pending=page.waitForRequest(request=>candidatesPath(new URL(request.url())));
    const aborted=page.waitForEvent('requestfailed',{predicate:request=>candidatesPath(new URL(request.url()))});
    await el('findMatches').evaluate(button=>button.click());
    await pending;
    await page.clock.runFor(9999);
    assert.equal(await el('findMatches').isDisabled(),true);
    await page.clock.runFor(1);
    await aborted;
    await el('matchStatus').filter({hasText:'Zeitlimit der Kandidatenanalyse erreicht'}).waitFor();
    assert.equal(await el('findMatches').isEnabled(),true);
    assert.equal(await el('matchResults').getAttribute('aria-busy'),'false');
    assert.equal(await el('exportPrompt').inputValue(),blueprint.prompt);
  }finally{releaseTimeout();if(reachedTimeoutRoute)await routeSettled;await page.unroute(candidatesPath,slowCandidate);await page.clock.resume()}
  await el('findMatches').click();
  await el('matchStatus').filter({hasText:'1 Untersuchungskandidat'}).waitFor();
  let releaseOnLeave,settledOnLeave,seenOnLeave=false;
  const holdOnLeave=new Promise(resolve=>{releaseOnLeave=resolve});
  const doneOnLeave=new Promise(resolve=>{settledOnLeave=resolve});
  const routeOnLeave=async route=>{
    seenOnLeave=true;
    await holdOnLeave;
    try{await route.fulfill({json:acceptedCandidates})}catch{}
    finally{settledOnLeave()}
  };
  await page.route(candidatesPath,routeOnLeave);
  try{
    const pending=page.waitForRequest(request=>candidatesPath(new URL(request.url())));
    const aborted=page.waitForEvent('requestfailed',{predicate:request=>candidatesPath(new URL(request.url()))});
    await el('findMatches').click();
    await pending;
    await el('hubTab').click();
    await aborted;
    await el('matchTab').click();
    await el('matchStatus').filter({hasText:'beim Tabwechsel abgebrochen'}).waitFor();
    assert.equal(await matchDraft.count(),0);
    assert.equal(await el('findMatches').isEnabled(),true);
    assert.equal(await el('exportPrompt').inputValue(),blueprint.prompt);
  }finally{releaseOnLeave();if(seenOnLeave)await doneOnLeave;await page.unroute(candidatesPath,routeOnLeave)}
  await el('findMatches').click();
  await el('matchStatus').filter({hasText:'1 Untersuchungskandidat'}).waitFor();
  await writeFile(taskPath,'{}');
  await clickApi('refreshRoadmap','/api/ecosystem/roadmap',503);
  await el('exportFreshness').filter({hasText:'Noch nicht erneut bestätigt'}).waitFor();
  await matchDraft.focus();
  await page.keyboard.press('Enter');
  await el('exportOrigin').filter({hasText:'Untersuchungsvorschlag: fixture/source → fixture/target. Nicht gespeichert.'}).waitFor();
  assert.equal(await page.evaluate(()=>document.activeElement.id),'exportPrompt');
  assert.equal(await el('exportFreshness').isHidden(),true);
  assert.equal(await el('exportPrompt').inputValue(),blueprint.prompt);
  await writeFile(taskPath,taskJson);
  await clickApi('refreshRoadmap','/api/ecosystem/roadmap',200);
  assert.match(await el('exportOrigin').textContent(),/Nicht gespeichert/);
  const save = page.getByRole('button', {name:'In Roadmap übernehmen'});
  await writeFile(taskPath, '{}');
  await save.click();
  await statusText('roadmapSaveStatus', 'Auftrag gespeichert: ' + id.slice(0,12));
  await statusText('roadmapStatus', 'Letzter geladener Stand sichtbar');
  postStatus = 409; postBody = {error:'roadmap capacity reached', code:'roadmap_capacity'};
  await save.click();
  await statusText('roadmapSaveStatus', 'Roadmap voll');
  assert.equal(await el('roadmapRetry').isHidden(), true);
  postBody = {error:'candidate changed or unavailable'};
  await save.click();
  await statusText('roadmapSaveStatus', 'Kandidat nicht mehr aktuell');
  assert.equal(await el('roadmapRetry').isHidden(), true);
  postStatus = 503; postBody = {error:'roadmap persistence unavailable'};
  await save.click();
  await statusText('roadmapSaveStatus', 'Speicherung nicht bestätigt');
  assert.equal(posts, 4);
  assert.equal(await el('roadmapRetry').isVisible(), true);
  await el('matchNeed').selectOption(candidateNeed);
  assert.equal(await save.count(), 0);
  assert.equal(posts, 4);
  await writeFile(taskPath, taskJson);
  postStatus=200;postBody=JSON.parse(taskJson);
  await el('roadmapRetry').click();
  await statusText('roadmapSaveStatus','Auftrag gespeichert: '+id.slice(0,12));
  assert.equal(await el('roadmapRetry').isHidden(),true);
  assert.equal(posts,5);
  await statusText('roadmapStatus','1 gespeicherte Aufgaben');
  await el('matchNeed').selectOption(blueprint.category);
  await el('findMatches').click();
  await statusText('matchStatus','1 Untersuchungskandidat');
  postBody={...JSON.parse(taskJson),blueprint:{...blueprint,revision:'c'.repeat(40)}};
  await save.click();
  await statusText('roadmapSaveStatus','Speicherung nicht bestätigt');
  assert.equal(await el('roadmapRetry').isVisible(),true);
  assert.equal(posts,6);
  assert.equal(await el('roadmapList').locator('article').count(),1);
  postBody=JSON.parse(taskJson);
  await el('roadmapRetry').click();
  await statusText('roadmapSaveStatus','Auftrag gespeichert: '+id.slice(0,12));
  assert.equal(posts,7);
  assert.equal(await el('roadmapRetry').isHidden(),true);
  await page.locator('#refreshRoadmap:enabled').waitFor({state:'attached'});
  const oldListGets=listGets;
  let releasePost;
  heldPost=new Promise(resolve=>{releasePost=resolve});
  const whileVisible=page.waitForRequest(request=>request.url()===roadmapPath&&request.method()==='POST');
  try{
    await save.click();
    await whileVisible;
    await el('hubTab').click();
    releasePost();
    await statusText('roadmapStatus','Auftrag gespeichert. Aufgaben neu laden.');
    assert.equal(posts,8);
    assert.equal(listGets,oldListGets);
  }finally{releasePost();heldPost=null}
  await el('matchTab').click();
  assert.equal(await el('roadmapList').locator('article').count(),1);
  await clickApi('refreshRoadmap','/api/ecosystem/roadmap',200);
  assert.equal(listGets,oldListGets+1);
  await el('roadmapList').getByRole('button',{name:'Gespeicherten Prompt öffnen'}).click();
  assert.equal(await el('handoffChat').isEnabled(),true);
  const denyCandidate=route=>route.continue({headers:{...route.request().headers(),'x-nexusforge-token':'invalid-local-test-token'}});
  await page.route(candidatesPath,denyCandidate);
  try{
    await el('findMatches').focus();
    const denied=page.waitForResponse(response=>candidatesPath(new URL(response.url())));
    await page.keyboard.press('Enter');
    assert.equal((await denied).status(),401);
    await el('matchStatus').filter({hasText:'Zugriff verweigert'}).waitFor();
    assert.equal(await page.evaluate(()=>document.activeElement.id),'token');
    assert.equal(await el('exportPrompt').inputValue(),'');
    assert.equal(await el('handoffChat').isEnabled(),false);
    assert.equal(await el('roadmapList').locator('article').count(),0);
  }finally{await page.unroute(candidatesPath,denyCandidate)}
  await clickApi('refreshRoadmap','/api/ecosystem/roadmap',200);
  assert.equal(await el('roadmapList').locator('article').count(),1);
  await el('roadmapList').getByRole('button',{name:'Gespeicherten Prompt öffnen'}).click();
  await el('hubTab').click();
  await el('repoSearch').fill(blueprint.target);
  const denyScan=route=>route.continue({headers:{...route.request().headers(),'x-nexusforge-token':'invalid-local-test-token'}});
  await page.route(scanPath,denyScan);
  try{
    const denied=page.waitForResponse(response=>scansFor(response.request(),blueprint.target));
    await analyze.click();
    assert.equal((await denied).status(),401);
    await el('scanStatus').filter({hasText:'Zugriff verweigert'}).waitFor();
    assert.equal(await page.evaluate(()=>document.activeElement.id),'token');
    assert.equal(await el('scanResult').textContent(),'');
    assert.equal(await el('repoList').locator('article').count(),0);
    assert.equal(await el('roadmapList').locator('article').count(),0);
    assert.equal(await el('exportPrompt').inputValue(),'');
  }finally{await page.unroute(scanPath,denyScan)}
  await clickApi('syncRepos','/api/ecosystem/repositories',200);
  await el('matchTab').click();
  await clickApi('refreshRoadmap','/api/ecosystem/roadmap',200);
  assert.equal(await el('roadmapList').locator('article').count(),1);
  await el('roadmapList').getByRole('button',{name:'Gespeicherten Prompt öffnen'}).click();
  await el('hubTab').click();
  await clickApi('syncRepos','/api/ecosystem/repositories',200);
  await el('matchTab').click();
  assert.equal(await el('exportPrompt').inputValue(),blueprint.prompt);
  assert.match(await el('exportOrigin').textContent(),/Gespeicherter Auftrag/);
  assert.equal(await el('handoffChat').isEnabled(),true);
  await el('hubTab').click();
  const denyInventory=route=>route.continue({headers:{...route.request().headers(),'x-nexusforge-token':'invalid-local-test-token'}});
  await page.route(repositoriesPath,denyInventory);
  try{
    await el('syncRepos').focus();
    const denied=page.waitForResponse(response=>response.url()===repositoriesPath);
    await page.keyboard.press('Enter');
    assert.equal((await denied).status(),401);
    await el('inventoryStatus').filter({hasText:'Zugriff verweigert'}).waitFor();
    assert.equal(await page.evaluate(()=>document.activeElement.id),'token');
    assert.equal(await el('repoList').locator('article').count(),0);
    assert.equal(await el('matchSource').locator('option').count(),1);
    assert.equal(await el('roadmapList').locator('article').count(),0);
    assert.equal(await el('exportOrigin').textContent(),'');
    assert.equal(await el('handoffChat').isEnabled(),false);
  }finally{await page.unroute(repositoriesPath,denyInventory)}
  await el('matchTab').click();
  await clickApi('refreshRoadmap','/api/ecosystem/roadmap',200);
  await page.unroute(repositoriesPath);
  await page.unroute(candidatesPath);
  await page.unroute(roadmapPath);
  console.log('PASS Chromium localhost: POST acknowledgment and capacity message (HTTP fixtures); actual Go refresh 503 kept separate');
  await el('roadmapList').getByRole('button', { name: 'Gespeicherten Prompt öffnen' }).click();
  assert.equal(await el('exportPrompt').inputValue(), blueprint.prompt);
  await stopApp();
  await startApp(randomBytes(32).toString('hex'));
  await el('refreshRoadmap').focus();
  const startupDenied=page.waitForResponse(response=>response.url()===roadmapPath);
  await page.keyboard.press('Enter');
  assert.equal((await startupDenied).status(),401);
  await statusText('roadmapStatus', 'Zugriff verweigert');
  assert.equal(await page.evaluate(()=>document.activeElement.id),'token');
  await el('roadmapSearch').focus();
  const backgroundDenied=page.waitForResponse(response=>response.url()===roadmapPath);
  await el('refreshRoadmap').evaluate(e=>e.click());
  assert.equal((await backgroundDenied).status(),401);
  await page.locator('#refreshRoadmap:enabled').waitFor({state:'attached'});
  assert.equal(await page.evaluate(()=>document.activeElement.id),'roadmapSearch');
  assert.equal(await el('roadmapList').textContent(), '');
  assert.equal(await el('exportPrompt').inputValue(), '');
  assert.equal(await el('roadmapSaveStatus').textContent(), '');
  await el('hubTab').click();
  await el('repoSearch').fill('old-session-project');
  let releaseOldInventory,finishOldInventory,seenOldInventory=false;
  const oldInventoryHold=new Promise(resolve=>{releaseOldInventory=resolve});
  const oldInventoryDone=new Promise(resolve=>{finishOldInventory=resolve});
  const oldSessionInventory=async route=>{
    seenOldInventory=true;
    await oldInventoryHold;
    try{await route.fulfill({json:healthyInventory})}catch{}
    finally{finishOldInventory()}
  };
  await page.route(repositoriesPath,oldSessionInventory);
  try{
    const pending=page.waitForRequest(request=>request.url()===repositoriesPath);
    const aborted=page.waitForEvent('requestfailed',{predicate:request=>request.url()===repositoriesPath});
    await el('syncRepos').click();
    await pending;
    await el('networkTab').click();
    await el('networkSearch').fill('old-session-project');
    await el('token').fill(randomBytes(32).toString('hex'));
    await aborted;
    await el('inventoryStatus').filter({hasText:'Zugriff geändert'}).waitFor({state:'attached'});
    assert.equal(await el('repoList').getAttribute('aria-busy'),null);
  }finally{releaseOldInventory();if(seenOldInventory)await oldInventoryDone;await page.unroute(repositoriesPath,oldSessionInventory)}
  await statusText('roadmapStatus', 'Zugriff geändert');
  assert.equal(await el('repoSearch').inputValue(),'');
  assert.equal(await el('networkSearch').inputValue(),'');
  await page.route(repositoriesPath,route=>route.fulfill({json:{
    repositories:[{id:9901,full_name:'new-session/project',default_branch:'main'}],
    retrieved_at:'2026-01-01T00:00:00Z',
  }}));
  await el('hubTab').click();
  await clickApi('syncRepos','/api/ecosystem/repositories',200);
  await statusText('repoList','new-session/project');
  assert.doesNotMatch(await el('repoList').textContent(),/old-session-project|fixture\//);
  await page.unroute(repositoriesPath);
  console.log('PASS Chromium localhost: changing the access token clears both project searches (HTTP fixture)');
  await el('token').fill('');
  await stopApp('SIGTERM');
  const modelRequests=[];
  let modelGate=null, notifyModelEntered=null, notifyModelAborted=null, modelStatus=200;
  modelFixture=createHTTPServer(async (req,res)=>{
    const parts=[];
    for await(const piece of req)parts.push(piece);
    modelRequests.push({path:req.url,method:req.method,
      authorized:('authorization' in req.headers)||('x-nexusforge-token' in req.headers),
      payload:JSON.parse(Buffer.concat(parts).toString('utf8'))});
    res.once('close',()=>{if(!res.writableEnded)notifyModelAborted?.()});
    notifyModelEntered?.();
    if(modelGate)await modelGate;
    if(res.destroyed)return;
    res.writeHead(modelStatus,{'content-type':'application/json'});
    if(modelStatus!==200){res.end(JSON.stringify({error:'local fixture offline'}));return}
    res.end(JSON.stringify({choices:[{message:{content:'Antwort des lokalen Protokoll-Testdienstes'}}]}));
  }).listen(0,'127.0.0.1');
  await once(modelFixture,'listening');
  await startApp(token,'http://127.0.0.1:'+modelFixture.address().port);
  const response=await fetch(origin+'/api/ecosystem/roadmap',{
    headers:{'X-NexusForge-Token':token},signal:AbortSignal.timeout(1000),
  });
  assert.equal(response.status,200);
  assert.deepEqual((await response.json()).tasks,[JSON.parse(taskJson)]);
  console.log('PASS real process: SIGTERM exits cleanly and replacement serves an unchanged stored task');
  await page.reload();
  await el('token').fill(token);
  await clickApi('connect','/api/providers',200);
  assert.equal(modelRequests.length,0);
  assert.equal(await el('modelEvidence').textContent(),'');
  await el('chatTab').click();
  const question='Lokaler Pfadtest';
  await el('prompt').fill(question);
  const reply=await clickApi('send','/api/chat',200);
  assert.equal(reply.provider,'Ollama');
  assert.equal(reply.model,'local-browser-smoke');
  await el('history').filter({hasText:'Ollama: Antwort des lokalen Protokoll-Testdienstes'}).waitFor();
  assert.deepEqual(modelRequests,[{path:'/v1/chat/completions',method:'POST',authorized:false,
    payload:{model:'local-browser-smoke',max_tokens:1024,messages:[{role:'user',content:question}]}}]);
  console.log('PASS Browser → genuine Go chat endpoint → loopback Ollama protocol fixture; no model inference');
  await el('modelEvidence').filter({hasText:'Letzte Chat-Antwort dieser Sitzung: Ollama / local-browser-smoke'}).waitFor();
  await clickApi('connect','/api/providers',200);
  assert.match(await el('status').textContent(),/Konfiguriert, noch nicht live geprüft/);
  assert.match(await el('modelEvidence').textContent(),/Letzte Chat-Antwort dieser Sitzung/);
  const providerPath=origin+'/api/providers';
  let catalogFixture;
  const fakeCatalog=route=>route.fulfill({status:200,json:catalogFixture});
  await page.route(providerPath,fakeCatalog);
  try{
    for(const bad of [{providers:[]},{evidence:'configuration_only',providers:[],configured_route_count:1},
       {evidence:'configuration_only',providers:[{name:'fixture'}],configured_route_count:1}]){
      catalogFixture=bad;
      await clickApi('connect','/api/providers',200);
      await el('status').filter({hasText:'Modellkonfiguration nicht verifiziert'}).waitFor();
      assert.match(await el('modelEvidence').textContent(),/Letzte Chat-Antwort dieser Sitzung/);
    }
    catalogFixture={evidence:'configuration_only',providers:[],configured_route_count:0};
    await clickApi('connect','/api/providers',200);
    await el('status').filter({hasText:'Keine Modellroute konfiguriert'}).waitFor();
  }finally{await page.unroute(providerPath,fakeCatalog)}
  await clickApi('connect','/api/providers',200);
  await el('status').filter({hasText:'Konfiguriert, noch nicht live geprüft'}).waitFor();
  assert.equal(modelRequests.length,1);
  assert.equal(await el('prompt').inputValue(),'');
  let releaseModel;
  modelGate=new Promise(resolve=>{releaseModel=resolve});
  const enteredModel=new Promise(resolve=>{notifyModelEntered=resolve});
  const waitingReply=page.waitForResponse(response=>response.url()===origin+'/api/chat');
  try{
    await el('prompt').fill('Zweite Nachricht');
    await el('send').click();
    await enteredModel;
    await el('chatStatus').filter({hasText:'Warte auf Modellantwort'}).waitFor();
    await el('prompt').fill('Mein neuer Entwurf');
    releaseModel();
    assert.equal((await waitingReply).status(),200);
    await el('history').filter({hasText:'Du: Zweite Nachricht'}).waitFor();
    assert.equal(await el('prompt').inputValue(),'Mein neuer Entwurf');
    assert.equal(await el('send').isEnabled(),true);
    assert.deepEqual(modelRequests.at(-1).payload.messages,[
      {role:'user',content:question},
      {role:'assistant',content:'Antwort des lokalen Protokoll-Testdienstes'},
      {role:'user',content:'Zweite Nachricht'},
    ]);
  }finally{releaseModel();modelGate=null;notifyModelEntered=null}
  assert.equal(await el('send').getAttribute('aria-describedby'),'chatStatus');
  modelStatus=503;
  await clickApi('send','/api/chat',503);
  await el('chatStatus').filter({hasText:'Keine Modellroute hat geantwortet'}).waitFor();
  assert.equal(await el('prompt').inputValue(),'Mein neuer Entwurf');
  assert.equal(await el('history').locator('.msg').count(),2);
  modelStatus=200;
  await clickApi('send','/api/chat',200);
  await el('chatStatus').filter({hasText:'Antwort von Ollama'}).waitFor();
  assert.equal(await el('prompt').inputValue(),'');
  assert.equal(await el('history').locator('.msg').count(),3);
  assert.deepEqual(modelRequests.at(-1).payload.messages,modelRequests.at(-2).payload.messages);
  let releaseOldChat;
  modelGate=new Promise(resolve=>{releaseOldChat=resolve});
  const oldChatEntered=new Promise(resolve=>{notifyModelEntered=resolve});
  const upstreamCanceled=new Promise(resolve=>{notifyModelAborted=resolve});
  try{
    const browserCanceled=page.waitForEvent('requestfailed',{predicate:req=>req.url()===origin+'/api/chat'});
    await el('prompt').fill('Alte Sitzung');
    await el('send').click();
    await oldChatEntered;
    await el('token').fill('isolated-invalid-token');
    await browserCanceled;
    await Promise.race([upstreamCanceled,delay(2500).then(()=>{throw Error('Old upstream chat did not cancel')})]);
    assert.equal(await el('history').textContent(),'');
    assert.equal(await el('chatStatus').textContent(),'');
    assert.equal(await el('modelEvidence').textContent(),'');
    assert.equal(await el('send').isEnabled(),true);
  }finally{releaseOldChat();modelGate=null;notifyModelEntered=null;notifyModelAborted=null}
  await el('token').fill(token);
  await el('prompt').fill('Neue Sitzung');
  await clickApi('send','/api/chat',200);
  await el('history').filter({hasText:'Du: Neue Sitzung'}).waitFor();
  assert.deepEqual(modelRequests.at(-1).payload.messages,[{role:'user',content:'Neue Sitzung'}]);
  let releaseTimedChat;
  modelGate=new Promise(resolve=>{releaseTimedChat=resolve});
  const timedChatEntered=new Promise(resolve=>{notifyModelEntered=resolve});
  await page.clock.pauseAt((await page.evaluate(()=>Date.now()))+1000);
  try{
    await el('prompt').fill('Entwurf mit Zeitlimit');
    const canceled=page.waitForEvent('requestfailed',{predicate:req=>req.url()===origin+'/api/chat'});
    await el('send').evaluate(button=>button.click());
    await timedChatEntered;
    await page.clock.runFor(59999);
    assert.equal(await el('send').isDisabled(),true);
    await page.clock.runFor(1);
    await canceled;
    await el('chatStatus').filter({hasText:'Zeitlimit für die Modellantwort erreicht'}).waitFor();
    assert.equal(await el('send').isEnabled(),true);
    assert.equal(await el('prompt').inputValue(),'Entwurf mit Zeitlimit');
    assert.equal(await el('history').locator('.msg').count(),1);
  }finally{releaseTimedChat();modelGate=null;notifyModelEntered=null;await page.clock.resume()}
  await clickApi('send','/api/chat',200);
  await el('history').filter({hasText:'Du: Entwurf mit Zeitlimit'}).waitFor();
  assert.equal(await el('history').locator('.msg').count(),2);
  let releaseManualChat;
  modelGate=new Promise(resolve=>{releaseManualChat=resolve});
  const manualChatEntered=new Promise(resolve=>{notifyModelEntered=resolve});
  try{
    await el('prompt').fill('Manueller Abbruchtest');
    const canceled=page.waitForEvent('requestfailed',{predicate:req=>req.url()===origin+'/api/chat'});
    await el('send').click();
    await manualChatEntered;
    await el('cancelChat').focus();
    await page.keyboard.press('Enter');
    await canceled;
    await el('chatStatus').filter({hasText:'Anfrage abgebrochen'}).waitFor();
    assert.equal(await page.evaluate(()=>document.activeElement.id),'send');
    assert.equal(await el('cancelChat').isHidden(),true);
    assert.equal(await el('prompt').inputValue(),'Manueller Abbruchtest');
    assert.equal(await el('history').locator('.msg').count(),2);
  }finally{releaseManualChat();modelGate=null;notifyModelEntered=null}
  await clickApi('send','/api/chat',200);
  await el('history').filter({hasText:'Du: Manueller Abbruchtest'}).waitFor();
  assert.equal(await el('history').locator('.msg').count(),3);
  const oversizedDraft="\u0001".repeat(11_000);
  let excessRequests=0;
  const countExcess=req=>{if(req.url()===origin+'/api/chat')excessRequests++};
  page.on('request',countExcess);
  try{
    await el('prompt').fill(oversizedDraft);
    await el('send').click();
    await el('chatStatus').filter({hasText:'Diese Nachricht ist zu lang.'}).waitFor();
    assert.equal(await el('prompt').inputValue(),oversizedDraft);
    assert.equal(excessRequests,0);
    assert.equal(await el('history').locator('.msg').count(),3);
  }finally{page.off('request',countExcess)}
  const chatPath=origin+'/api/chat';
  let malformedChat=null;
  const malformedChatResponse=route=>route.fulfill({status:200,json:malformedChat});
  await page.route(chatPath,malformedChatResponse);
  try{
    await el('prompt').fill('Entwurf trotz ungültiger Antwort');
    for(const payload of [null,{provider:'fixture',content:'missing model'},{provider:'fixture',model:'fixture',content:'   '}]){
      malformedChat=payload;
      await clickApi('send','/api/chat',200);
      await el('chatStatus').filter({hasText:'Ungültige Modellantwort'}).waitFor();
      assert.equal(await el('prompt').inputValue(),'Entwurf trotz ungültiger Antwort');
      assert.equal(await el('history').locator('.msg').count(),3);
    }
  }finally{await page.unroute(chatPath,malformedChatResponse)}
  await clickApi('send','/api/chat',200);
  await el('history').filter({hasText:'Du: Entwurf trotz ungültiger Antwort'}).waitFor();
  assert.equal(await el('history').locator('.msg').count(),4);
  for(let turn=5;turn<=16;turn++){
    await el('prompt').fill('Kontexttest '+turn);
    await clickApi('send','/api/chat',200);
    await el('history').filter({hasText:'Du: Kontexttest '+turn}).waitFor();
    if(turn===14)assert.equal(await el('chatContextStatus').textContent(),'');
    if(turn===15)assert.equal(await el('chatContextStatus').textContent(),'');
  }
  await el('chatContextStatus').filter({hasText:'Ein älterer Austausch wurde nicht an das Modell gesendet'}).waitFor();
  assert.equal(await el('history').locator('.msg').count(),16);
  assert.equal(modelRequests.at(-1).payload.messages.length,29);
  assert.equal(modelRequests.at(-1).payload.messages[0].content,'Entwurf mit Zeitlimit');
  assert.match(await el('history').locator('.msg').first().textContent(),/Neue Sitzung/);
  assert.equal(await el('prompt').getAttribute('aria-describedby'),'chatShortcut');
  const beforeKeyboard=modelRequests.length;
  await el('prompt').fill('Erste Zeile');
  await el('prompt').press('End');
  await el('prompt').press('Enter');
  await page.keyboard.type('Zweite Zeile');
  assert.equal(modelRequests.length,beforeKeyboard);
  assert.equal(await el('prompt').inputValue(),'Erste Zeile\nZweite Zeile');
  const sentByShortcut=page.waitForResponse(response=>response.url()===chatPath);
  await el('prompt').press('Control+Enter');
  assert.equal((await sentByShortcut).status(),200);
  await el('history').filter({hasText:'Du: Erste Zeile'}).waitFor();
  assert.equal(modelRequests.length,beforeKeyboard+1);
  assert.equal(modelRequests.at(-1).payload.messages.at(-1).content,'Erste Zeile\nZweite Zeile');
  assert.equal(await page.getByRole('log',{name:'Chatverlauf'}).getAttribute('id'),'history');
  const expectedRequests=modelRequests.length;
  await el('prompt').fill('Ungesendeter Entwurf darf nicht exportiert werden');
  const exported=page.waitForEvent('download');
  await el('exportChat').click();
  const file=await exported;
  assert.equal(file.suggestedFilename(),'nexusforge-chat.txt');
  const exportedText=await readFile(await file.path(),'utf8');
  assert.ok(exportedText.startsWith('Du: Neue Sitzung\n\nAssistent: '));
  assert.ok(exportedText.includes('Du: Erste Zeile\nZweite Zeile'));
  assert.ok(!exportedText.includes('Ungesendeter Entwurf'));
  assert.ok(!exportedText.includes(token));
  assert.equal(modelRequests.length,expectedRequests);
  await el('token').fill('unusable-after-export');
  assert.equal(await el('exportChat').isDisabled(),true);
  assert.equal(await el('history').textContent(),'');
  assert.deepEqual(errors, []);
  assert.deepEqual(outside, []);
  console.log('PASS Chromium localhost: auth 401/200, provider configuration only, 4 tabs at 390px, roadmap disk read across restart, stale read/recovery, denied-session clearing and editable chat handoff; no external requests or page errors');
} finally {
  try {
    await browser?.close();
  } finally {
    try {
      await stopApp();
    } finally {
      if(modelFixture){modelFixture.closeAllConnections();await new Promise(resolve=>modelFixture.close(resolve))}
      await rm(storage, { recursive: true, force: true });
    }
  }
}
