import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { createHash } from 'node:crypto';
import { createServer } from 'node:http';
import { once } from 'node:events';
import { createRequire } from 'node:module';

const width=Number(process.env.DOT_VIEWPORT_WIDTH||390);
assert.ok(width===320||width===390);
const { chromium }=createRequire(import.meta.url)(process.env.PLAYWRIGHT_MODULE||'playwright');
const source=await readFile(new URL('../internal/server/ui.go',import.meta.url),'utf8');
const shell=/const indexHTML = \`([\s\S]*)\`\s*$/.exec(source)?.[1];
assert.ok(shell);
const [atlasCSS, atlasSVG] = await Promise.all(['atlas.css', 'atlas.svg'].map(
 file => readFile(new URL('../internal/server/ui/' + file, import.meta.url), 'utf8')
));
const html=shell.replace('/* ATLAS_STYLE */',()=>atlasCSS).replace('<!-- ATLAS_ART -->',()=>atlasSVG);
const receiptPath=process.env.NX_DOT_REAL_RECEIPT;
const realReceiptBytes=receiptPath?await readFile(receiptPath):null;
const realReceipt=realReceiptBytes?JSON.parse(realReceiptBytes.toString('utf8')):null;
if(realReceipt){
 assert.equal(realReceipt.source_repository,'niknight1403/Nexusforge');
 assert.match(process.env.NX_DOT_REAL_REVISION||'',/^[a-f0-9]{40}$/);
 assert.equal(realReceipt.revision,process.env.NX_DOT_REAL_REVISION);
 assert.equal(createHash('sha256').update(realReceiptBytes).digest('hex'),process.env.NX_DOT_REAL_RECEIPT_SHA256);
}
const templateBytes=process.env.NX_DOT_TEMPLATE_RECEIPT?await readFile(process.env.NX_DOT_TEMPLATE_RECEIPT):null;
if(templateBytes){
 assert.ok(realReceipt);
 const template=JSON.parse(templateBytes);
 assert.equal(template.revision,realReceipt.revision);
 assert.equal(template.operation,'portfolio-template-replay');
 assert.equal(createHash('sha256').update(templateBytes).digest('hex'),process.env.NX_DOT_TEMPLATE_SHA256);
}
const freshReviewBytes=process.env.NX_DOT_FRESH_REVIEW?await readFile(process.env.NX_DOT_FRESH_REVIEW):null;
if(freshReviewBytes){
 assert.ok(templateBytes&&realReceipt);
 assert.equal(JSON.parse(freshReviewBytes).revision,realReceipt.revision);
 assert.equal(createHash('sha256').update(freshReviewBytes).digest('hex'),process.env.NX_DOT_FRESH_REVIEW_SHA256);
}
const names=[realReceipt?.source_repository||'fixture/alpha','fixture/beta','fixture/gamma','fixture/delta','fixture/epsilon'];
const revision=realReceipt?.revision||'a'.repeat(40);
const malicious='<img src=x onerror="globalThis.dotXss=true">';
let delayed=false,denied=false,release,started,seen=[];
const server=createServer(async(req,res)=>{
 if(req.url==='/'){res.writeHead(200,{'content-type':'text/html'}).end(html);return}
 const json=(code,body)=>res.writeHead(code,{'content-type':'application/json'}).end(JSON.stringify(body));
 if(req.headers['x-nexusforge-token']!=='browser-fixture')return json(401,{error:'unauthorized'});
 const path=new URL(req.url,'http://127.0.0.1');
 if(path.pathname==='/api/dot/portfolio'){
  if(denied)return json(429,{error:'fixture quota'});
  const later=path.searchParams.get('offset')==='10';
  return json(200,{repositories:(later?names.slice(4):names.slice(0,4)).map(name=>({name,category:'Active-Core',visibility:'private',
   revision,license:malicious,detail_status:'verified',open_prs:null,size_kb:24,signals:['Missing README']})),
   total:5,scope:'accessible',next_offset:later?null:10});
 }
 const chunks=[];for await(const data of req)chunks.push(data);
 const body=JSON.parse(Buffer.concat(chunks).toString());seen.push([path.pathname,body]);
 if(path.pathname==='/api/dot/cleanup/plan')return json(200,{mode:'dry-run',id:'fixture-plan',audit_status:'stored',audit_id:'b'.repeat(64),actions:[{risk:'HIGH',repository:names[0],kind:'backup-needed',reason:'Relative to fixture',rollback:'Manual recovery only'}]});
 if(path.pathname==='/api/dot/workspace'){
  if(delayed){started();await new Promise(ok=>{release=ok})}
  return json(200,{mode:'read-only-snapshot',repositories:body.repositories.map(repository=>({
   repository,revision,default_branch:'main',files:[{path:'go.mod',size:48}],
   suggestions:[{kind:'improvement',title:'Document setup',evidence:['go.mod'],spec_md:'# SPEC fixture',tasks_md:'# TASKS fixture'}]
  }))});
 }
 return json(404,{error:'unknown route'});
});
server.listen(0,'127.0.0.1');
await once(server,'listening');
const origin='http://127.0.0.1:'+server.address().port;
let browser;
try{
 browser=await chromium.launch({...(process.env.CHROMIUM_EXECUTABLE?{executablePath:process.env.CHROMIUM_EXECUTABLE}:{}),
  args:['--disable-background-networking']});
 const context=await browser.newContext({viewport:{width,height:844},isMobile:true,hasTouch:true});
 const outside=[],errors=[];
 await context.route('**/*',route=>{
  if(new URL(route.request().url()).origin===origin)return route.continue();
  outside.push(route.request().url());return route.abort();
 });
 const legacyDOM=process.env.DOT_LEGACY_DOM==='1';
 if(legacyDOM) await context.addInitScript(()=>{
   for(const prototype of [Element.prototype,Document.prototype,DocumentFragment.prototype]){
     delete prototype.replaceChildren;
   }
   delete Object.hasOwn;
 });
 const page=await context.newPage();page.on('pageerror',e=>errors.push(e.message));
 page.setDefaultTimeout(5000);
 const el=id=>page.locator('#'+id);
 const tap=async(locator)=>{
  await locator.evaluate(node=>node.scrollIntoView({block:'center',inline:'nearest',behavior:'instant'}));
  await locator.tap();
 };
 // Die UI versendet strenge CSP (`script-src` ohne `unsafe-eval`).
 // Playwrights waitForFunction wertet Prädikate im Seitenkontext aus und
 // scheidet unter dieser CSP aus; der Side-Status wird daher vom Knoten
 // aus über textContent abgefragt, ohne Funktionseinschleusung.
 const waitForText=async(locator,value,timeoutMs=5000)=>{const deadline=Date.now()+timeoutMs;let last='';while(Date.now()<deadline){last=await locator.textContent();if(last.includes(value))return;await new Promise(resolve=>setTimeout(resolve,100))}throw new Error(`Status "${value}" nicht erreicht; zuletzt: ${JSON.stringify(last)}`)};
 const status=(id,t)=>waitForText(el(id),t);
 await page.goto(origin);
 if(legacyDOM){
   assert.deepEqual(await page.evaluate(()=>[typeof document.body.replaceChildren,typeof Object.hasOwn]),['undefined','undefined']);
 }
 await tap(el('openDot'));
 assert.equal(await el('dotHeading').evaluate(n=>n===document.activeElement),true);
 await el('dotLoad').click();
 await status('dotPortfolioStatus','Zugriff verweigert');
 await el('token').fill('browser-fixture');await el('dotLoad').click();
 await status('dotPortfolioStatus','5 sichtbare');
 const choose=(name)=>page.getByRole('button',{name:'Für DOT auswählen: '+name});
 assert.deepEqual(await page.evaluate(()=>[innerWidth,document.documentElement.scrollWidth]),[width,width]);
 for(const name of names.slice(0,3))await choose(name).click();
 assert.equal(await choose(names[3]).isDisabled(),true);
 await el('dotNext').click();
 await page.getByText(names[4],{exact:true}).waitFor();
 assert.equal(await choose(names[4]).isDisabled(),true);
 await status('dotSelectionStatus','3 von 3');
 await el('dotPlan').click();await status('dotActionStatus','Keine GitHub-Änderungen');
 assert.deepEqual(seen[0],['/api/dot/cleanup/plan',{repositories:names.slice(0,3)}]);
 await page.getByRole('heading',{name:'Dry-Run: keine Änderungen'}).waitFor();
 await page.getByText('Audit-Beleg: '+'b'.repeat(64),{exact:true}).waitFor();
 assert.deepEqual(await page.evaluate(()=>[innerWidth,document.documentElement.scrollWidth]),[width,width]);
 await tap(el('dotWorkspace'));await status('dotActionStatus','Snapshots bereit');
 assert.deepEqual(seen[1],['/api/dot/workspace',{repositories:names.slice(0,3)}]);
 const first=el('dotResult').locator('article').first();
 await first.getByText('Dateibaum (1 Dateipfade)').click();
 await first.getByText('go.mod · 48 Bytes').waitFor();
 await first.getByText('improvement · Document setup').click();
 assert.equal(await first.getByRole('textbox',{name:'Spec-Kit-Spezifikation'}).inputValue(),'# SPEC fixture');
 assert.equal(await first.getByRole('textbox',{name:'Spec-Kit-Aufgaben'}).inputValue(),'# TASKS fixture');
 assert.equal(await page.evaluate(()=>globalThis.dotXss),undefined);
 const receiptPanel=first.locator('details').filter({hasText:'Lokalen Go-Prüfbeleg prüfen'});
 await tap(receiptPanel.locator('summary'));
 const receipt={source_repository:names[0],revision,source_scope:'actual_project_checkout',
  state:'isolated_go_test_passed',tested_package:'./internal/portfolio',tests_executed:true,network:'none',
  publish_allowed:false,baseline_nonzero:true,source_checkout_unchanged:true,
  edit_origin:'recorded_local_model_response',live_inference_in_ci:false,patch_sha256:'c'.repeat(64),
  response_sha256:'2bd3928304505b5fa27a3ddb189d1b2aac3998932c8a240590d3703440430339',changed_paths:['internal/portfolio/classification.go','internal/portfolio/classification_test.go']};
 const loadReceipt=async(payload,override)=>{
  const buffer=Buffer.isBuffer(payload)?payload:Buffer.from(JSON.stringify(payload));
  await receiptPanel.getByLabel('Prüfbeleg (JSON)').setInputFiles({name:'runner.json',mimeType:'application/json',buffer});
  await receiptPanel.getByLabel('Erwartete SHA-256').fill(override||createHash('sha256').update(buffer).digest('hex'));
 };
 const receiptStatus=value=>waitForText(receiptPanel.getByRole('status'),value);
 const verify=receiptPanel.getByRole('button',{name:'Lokal prüfen'});
 const requestCount=seen.length;
 if(realReceiptBytes){
  const downloadEvent=page.waitForEvent('download');
  await tap(receiptPanel.getByRole('button',{name:'Lokalen Prüfauftrag speichern'}));
  const download=await downloadEvent;
  assert.equal(download.suggestedFilename(),'nexusforge-pruefauftrag.json');
  assert.deepEqual(JSON.parse(await readFile(await download.path(),'utf8')),{
   schema:'nexusforge-local-replay/v1',operation:'portfolio-replay',
   source_repository:'niknight1403/Nexusforge',revision,
  });
  assert.equal(await el('dotResult').locator('article').nth(1).locator('button').filter({hasText:'Lokalen Prüfauftrag speichern'}).count(),0);
  await loadReceipt(realReceiptBytes,process.env.NX_DOT_REAL_RECEIPT_SHA256);
  await tap(verify);
  await receiptStatus('Datei und Projektstand stimmen überein');
  const alteredBytes=Buffer.concat([realReceiptBytes,Buffer.from(' ')]);
  await loadReceipt(alteredBytes,process.env.NX_DOT_REAL_RECEIPT_SHA256);
  await tap(verify);
  await receiptStatus('SHA-256 stimmt nicht');
  if(templateBytes){
   const choice=receiptPanel.getByRole('combobox',{name:'Lokaler Prüfauftrag',exact:true});
   assert.equal(await choice.count(),1);
   assert.equal(await choice.isVisible(),true);
   await choice.selectOption('portfolio-template-replay');
   assert.equal(await receiptPanel.getByLabel('Erwartete SHA-256').inputValue(),'');
   assert.equal(await receiptPanel.getByLabel('Prüfbeleg (JSON)').inputValue(),'');
   const templateDownloadEvent=page.waitForEvent('download');
   await tap(receiptPanel.getByRole('button',{name:'Lokalen Prüfauftrag speichern'}));
   const templateDownload=await templateDownloadEvent;
   assert.equal(templateDownload.suggestedFilename(),'nexusforge-vorlagen-pruefauftrag.json');
   assert.deepEqual(JSON.parse(await readFile(await templateDownload.path(),'utf8')),{
    schema:'nexusforge-local-replay/v1',operation:'portfolio-template-replay',
    source_repository:'niknight1403/Nexusforge',revision,
   });
   await loadReceipt(realReceiptBytes,process.env.NX_DOT_REAL_RECEIPT_SHA256);
   await tap(verify);
   await receiptStatus('nicht zum ausgewählten Auftrag');
   await loadReceipt(templateBytes,process.env.NX_DOT_TEMPLATE_SHA256);
   await tap(verify);
   await receiptStatus('Datei und Projektstand stimmen überein');
   if(freshReviewBytes){
    const countBefore=seen.length;
    await loadReceipt(freshReviewBytes,process.env.NX_DOT_FRESH_REVIEW_SHA256);
    await tap(verify);
    await receiptStatus('Vorlagen-Prüfbericht (nur lesend)');
    await receiptStatus('Modellvorschlag: strings.TrimSpace(content)==""');
    await receiptStatus('Herkunft nicht bestätigt');
    await receiptStatus('Keine Release-Freigabe');
    const paste=receiptPanel.getByLabel('JSON-Text statt Datei');
    await paste.fill(freshReviewBytes.toString('utf8'));
    await tap(verify);
    await receiptStatus('Entweder eine Datei wählen oder JSON-Text einfügen.');
    await receiptPanel.getByLabel('Prüfbeleg (JSON)').setInputFiles([]);
    await tap(verify);
    await receiptStatus('Vorlagen-Prüfbericht (nur lesend)');
    await paste.fill(freshReviewBytes.toString('utf8')+' ');
    await tap(verify);
    await receiptStatus('SHA-256 stimmt nicht');
    await paste.fill('');
    await receiptPanel.getByLabel('Erwartete SHA-256').fill(process.env.NX_DOT_FRESH_REVIEW_SHA256);
    await paste.fill('ä'.repeat(8193));
    await tap(verify);
    await receiptStatus('JSON bis 16 KiB');
    await paste.fill('');
    console.log('PASS '+width+'px DOT pastes the exact fresh JSON locally and rejects mixed sources, tampering and oversize UTF-8.');
    const changed=Buffer.concat([freshReviewBytes,Buffer.from(' ')]);
    await loadReceipt(changed,process.env.NX_DOT_FRESH_REVIEW_SHA256);
    await tap(verify);
    await receiptStatus('SHA-256 stimmt nicht');
    for(const override of [{revision:'0'.repeat(40)},{publish_allowed:true},{expression:'<img src=x>'}]){
     const changed=Buffer.from(JSON.stringify({...JSON.parse(freshReviewBytes),...override}));
     await loadReceipt(changed,createHash('sha256').update(changed).digest('hex'));
     await tap(verify);
     await receiptStatus(override.revision?'gehört nicht zu diesem Projekt und Commit':'Ungültiger Vorlagen-Prüfbericht');
    }
    await choice.selectOption('portfolio-replay');
    await loadReceipt(freshReviewBytes,process.env.NX_DOT_FRESH_REVIEW_SHA256);
    await tap(verify);
    await receiptStatus('passt nicht zum ausgewählten Auftrag');
    assert.equal(seen.length,countBefore,'review import must not issue server requests');
    assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth),width);
    console.log('PASS '+width+'px DOT reads the actual fresh review locally and rejects wrong bytes, revision, flags and request type.');
   }
   await choice.selectOption('portfolio-replay');
   await loadReceipt(templateBytes,process.env.NX_DOT_TEMPLATE_SHA256);
   await tap(verify);
   await receiptStatus('nicht zum ausgewählten Auftrag');
   console.log('PASS '+width+'px DOT switches the two fixed requests and rejects cross-typed real Docker receipts.');
  }
  console.log('PASS actual Docker-produced NexusForge receipt: exact revision, exact bytes and tamper rejection; browser transport local fixture only');
 }
 await page.evaluate(()=>{
  const digest=crypto.subtle.digest.bind(crypto.subtle);
  crypto.subtle.digest=async(...args)=>{
   if(globalThis.dotHoldDigest){
    globalThis.dotHoldDigest=false;
    await new Promise(resolve=>{globalThis.dotReleaseDigest=resolve});
   }
   return digest(...args);
  };
 });
 await loadReceipt(receipt);await page.evaluate(()=>{globalThis.dotHoldDigest=true});await tap(verify);
 await receiptStatus('Prüfe Datei lokal');
 const digestDeadline=Date.now()+5000;
 while(!await page.evaluate(()=>typeof globalThis.dotReleaseDigest==='function')){
  assert.ok(Date.now()<digestDeadline,'digest did not start');await new Promise(r=>setTimeout(r,25));
 }
 await tap(receiptPanel.getByRole('button',{name:'Prüfung abbrechen'}));
 await page.evaluate(()=>globalThis.dotReleaseDigest());
 await receiptStatus('Prüfung abgebrochen');
 await loadReceipt(receipt);await tap(verify);await receiptStatus('Datei und Projektstand stimmen überein');
 assert.deepEqual(await page.evaluate(()=>[innerWidth,document.documentElement.scrollWidth]),[width,width]);
 await loadReceipt(receipt,'e'.repeat(64));await tap(verify);await receiptStatus('SHA-256 stimmt nicht');
 await loadReceipt({...receipt,source_repository:names[1]});await tap(verify);await receiptStatus('nicht zu diesem Projekt');
 await loadReceipt({...receipt,revision:'b'.repeat(40)});await tap(verify);await receiptStatus('nicht zu diesem Projekt');
 await loadReceipt({...receipt,network:'bridge'});await tap(verify);await receiptStatus('Kein vollständiger Beleg');
 assert.equal(seen.length,requestCount);
 await loadReceipt(receipt);await tap(verify);await receiptStatus('Datei und Projektstand stimmen überein');
 await tap(el('closeDot'));await tap(el('openDot'));
 assert.equal(await receiptPanel.getByRole('status').textContent(),'');
 assert.equal(await receiptPanel.getByLabel('Erwartete SHA-256').inputValue(),'');
 assert.equal(await receiptPanel.getByLabel('Prüfbeleg (JSON)').inputValue(),'');
 delayed=true;
 const requestStarted=new Promise(ok=>{started=ok});
 await tap(el('dotWorkspace'));await requestStarted;
 await el('token').fill('changed-fixture');
 release();
 await status('dotPortfolioStatus','Zugriff geändert');
 assert.equal(await el('dotPlan').isDisabled(),true);
 assert.equal(await el('dotSelection').locator('li').count(),0);
 assert.equal(await el('dotResult').textContent(),'');
 assert.equal(await el('dotPortfolio').textContent(),'');
 assert.equal(await el('dotResult').getAttribute('aria-busy'),null);
 denied=true;await el('token').fill('browser-fixture');await el('dotLoad').click();
 await status('dotPortfolioStatus','Kontingent erreicht');
 await tap(el('closeDot'));
 assert.equal(await el('dotPanel').isHidden(),true);
 assert.equal(await el('openDot').evaluate(n=>n===document.activeElement),true);
 assert.deepEqual(errors,[]);assert.deepEqual(outside,[]);
 console.log('PASS DOT UI at '+width+'px: selection, snapshots, local receipt integrity, cancellation, and privacy; local fixtures only');
 if(legacyDOM)console.log('PASS legacy DOM compatibility exercised without replaceChildren and Object.hasOwn');
}finally{
 release?.();await browser?.close();
 await new Promise(ok=>server.close(ok));
}
