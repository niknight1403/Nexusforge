import assert from 'node:assert/strict';
import { spawn } from 'node:child_process';
import { randomBytes } from 'node:crypto';
import { readFile } from 'node:fs/promises';
import { once } from 'node:events';
import { createServer } from 'node:net';
import { createRequire } from 'node:module';
import { setTimeout as delay } from 'node:timers/promises';

const exe=process.argv[2];
if(!exe)throw new Error('Usage: node scripts/test-capability-ui.mjs /path/to/nexusforge');
const {chromium}=createRequire(import.meta.url)(process.env.PLAYWRIGHT_MODULE||'playwright');
const portProbe=createServer().listen(0,'127.0.0.1');
await once(portProbe,'listening');
const origin='http://127.0.0.1:'+portProbe.address().port;
await new Promise(ok=>portProbe.close(ok));
const token=randomBytes(24).toString('hex');
const app=spawn(exe,[],{env:{...process.env,NEXUSFORGE_ADDR:new URL(origin).host,NEXUSFORGE_ACCESS_TOKEN:token},stdio:'ignore'});
let browser,release;
try{
 let ready=false;
 for(let i=0;i<80;i++){
  try{if((await fetch(origin+'/healthz')).ok){ready=true;break}}catch{}
  await delay(50);
 }
 assert.equal(ready,true,'Go service started');
 browser=await chromium.launch({...(process.env.CHROMIUM_EXECUTABLE?{executablePath:process.env.CHROMIUM_EXECUTABLE}:{}),args:['--disable-background-networking']});
 for(const width of [320,390]){
  let mode='normal',matched=0,scans=0,pending;
  const outside=[],errors=[];
  const context=await browser.newContext({viewport:{width,height:844},isMobile:true,hasTouch:true});
  await context.route('**/*',async route=>{
   const u=new URL(route.request().url());
   if(u.origin!==origin){outside.push(u.href);return route.abort()}
   const deliver=(json,status=200)=>route.fulfill({status,json});
   if(u.pathname==='/api/ecosystem/repositories')return deliver({retrieved_at:'2026-12-08T19:00:00Z',repositories:[
    {id:11,full_name:'fixture/go',language:'Go',default_branch:'main'},
    {id:12,full_name:'fixture/expo',language:'TypeScript',default_branch:'main'}
   ]});
   if(u.pathname==='/api/ecosystem/candidates'){matched++;return deliver({})}
   if(u.pathname!=='/api/ecosystem/scan')return route.continue();
   scans++;
   assert.equal(u.searchParams.get('format'),'graph');
   const name=u.searchParams.get('repository'),go=name==='fixture/go';
   assert.equal(route.request().headers()['x-nexusforge-token'],token);
   if(mode==='blocked')return deliver({error:'upstream'},429);
   if(mode==='invalid')return deliver({repo:{id:'fixture/other'}});
   if(mode==='manifest')return deliver({status:'invalid-manifest'},422);
   if(mode==='missing')return deliver({},404);
   if(mode==='denied')return deliver({},401);
   if(mode==='delayed'){pending();await new Promise(ok=>{release=ok})}
   const category='api-interface';
   return deliver({schemaVersion:'1.0.0',parserVersion:mode==='parser-change'?'3':'2',status:go?'valid':'partial',configsRead:2,configsSkipped:go?0:3,cacheHit:go,unexpectedAccessToken:token,
    configOmissions:mode==='legacy'?undefined:{scanLimit:go?0:1,size:go?0:1,encoding:go?0:mode==='bad-counts'?0:1,unknown:token},
    configSignals:[go?'ci-go-toolchain':'ci-node-toolchain','<img src=x onerror=alert(1)>'],
    repo:{id:name,revision:(go?'a':'b').repeat(40),stack:[go?'Go':'Expo'],entrypoints:['App.tsx'],
     capabilities:[category],dependencyEvidence:[{path:'package.json',dependency:'@trpc/server',category}],
     hygiene:{status:go?'green':'fail',hasReadme:true,hasGitignore:true,hasEnvExample:true,hasCiWorkflow:go,sensitiveFiles:go?0:1,buildArtifacts:0,leakedEnvFiles:[]}}
   }).catch(()=>{});
  });
  const page=await context.newPage();page.on('pageerror',err=>errors.push(err.message));
  page.setDefaultTimeout(5000);
  const el=id=>page.locator('#'+id);
  const card=name=>el('capabilityResults').locator('article').filter({has:page.getByRole('heading',{name,exact:true})});
  const scan=async name=>{
    const row=el('repoList').locator('article').filter({has:page.getByText(name,{exact:true})});
    const details=row.locator('details');
    if(!await details.evaluate(node=>node.open))await row.locator('summary').click();
    await row.getByRole('button',{name:'Capability-Befunde für '+name}).click();
  };
  const wait=(id,value)=>el(id).getByText(value,{exact:false}).waitFor();
  await page.goto(origin);
  await el('token').fill(token);await el('syncRepos').click();
  await scan('fixture/go');await wait('capabilityStatus','Befund geladen.');
  assert.equal(await el('capabilityHeading').evaluate(n=>n===document.activeElement),true);
  await card('fixture/go').locator('summary').click();
  await card('fixture/go').getByText('Befund aus Revisionscache',{exact:false}).waitFor();
  assert.equal(await el('capabilityResults').locator('img').count(),0);
  const handoff=card('fixture/go').getByRole('button',{name:'Match prüfen:',exact:false});
  assert.equal(await handoff.count(),1);
  await handoff.click();
  assert.equal(await el('matchSource').inputValue(),'fixture/go');
  assert.equal(await el('matchNeed').inputValue(),'api-interface');
  assert.equal(matched,0);
  await el('hubTab').click();
  await scan('fixture/expo');await wait('capabilityStatus','ausgelassen');
  assert.deepEqual(await page.evaluate(()=>[innerWidth,document.documentElement.scrollWidth]),[width,width]);
  assert.equal(await card('fixture/expo').getByText('Teilweise gelesen',{exact:true}).isVisible(),true);
  await el('capCompare').locator('summary').click();
  const beforeCompare=scans;
  await el('capCompareA').selectOption('fixture/go');
  await el('capCompareB').selectOption('fixture/go');
  await wait('capCompareStatus','verschiedene Projekte');
  const exportButton=el('capCompareExport');
  assert.equal(await exportButton.isDisabled(),true);
  await el('capCompareB').selectOption('fixture/expo');
  await wait('capCompareStatus','unvollständig');
  const compare=el('capCompareResults');
  await compare.getByText('a'.repeat(40),{exact:true}).waitFor();
  await compare.getByText('b'.repeat(40),{exact:true}).waitFor();
  const group=title=>compare.locator('section').filter({has:page.getByRole('heading',{name:title,exact:false})});
  await group('Beidseitig beobachtet').getByText('Abhängigkeit · @trpc/server (API-Schnittstelle)',{exact:true}).waitFor();
  await group('Nur bei fixture/go beobachtet').getByText('Konfiguration · Go in CI',{exact:true}).waitFor();
  await group('Nur bei fixture/expo beobachtet').getByText('Konfiguration · Node in CI',{exact:true}).waitFor();
  await compare.getByText('Ausgelassen: 1 × Scan-Limit · 1 × Dateigröße · 1 × kein UTF-8.').waitFor();
  await group('Nur bei fixture/go beobachtet').getByText('Bei fixture/expo wegen unvollständiger Prüfung nicht sicher auszuschließen.').waitFor();
  assert.equal(await group('Nur bei fixture/expo beobachtet').getByText('nicht sicher auszuschließen.',{exact:false}).count(),0);

  assert.equal(await compare.locator('img').count(),0);
  const download=async()=>{
   const [file]=await Promise.all([page.waitForEvent('download'),exportButton.click()]);
   assert.equal(file.suggestedFilename(),'nexusforge-capability-vergleich.json');
   assert.equal(await file.failure(),null);
   return readFile(await file.path(),'utf8');
  };
  const raw=await download();
  assert.equal(raw,await download(),'unchanged comparison yields identical export bytes');
  assert.equal(raw.includes(token),false);
  assert.equal(raw.includes('<img'),false);
  assert.deepEqual(JSON.parse(raw),{
   schemaVersion:'1.1.0',kind:'nexusforge-capability-comparison',parserVersion:'2',
   left:{repository:'fixture/go',revision:'a'.repeat(40),coverage:'valid',configsRead:2,configsSkipped:0,configOmissions:{scanLimit:0,size:0,encoding:0}},
   right:{repository:'fixture/expo',revision:'b'.repeat(40),coverage:'partial',configsRead:2,configsSkipped:3,configOmissions:{scanLimit:1,size:1,encoding:1}},
   shared:{items:[{type:'dependency',id:'@trpc/server',category:'api-interface'},{type:'capability',id:'api-interface'}],omitted:1},
   leftOnly:{items:[{type:'configuration',id:'ci-go-toolchain'},{type:'stack',id:'Go'}],omitted:0},
   rightOnly:{items:[{type:'configuration',id:'ci-node-toolchain'},{type:'stack',id:'Expo'}],omitted:0},
   limitation:'Nicht beobachtet heißt nicht, dass die Fähigkeit fehlt. Die Befunde prüfen keine Kompatibilität.'
  });
  assert.deepEqual(await page.evaluate(()=>[innerWidth,document.documentElement.scrollWidth]),[width,width]);
  assert.equal(scans,beforeCompare);
  assert.equal(matched,0);
  mode='legacy';await scan('fixture/expo');await compare.getByText('Gründe für ausgelassene Konfigurationen nicht verfügbar.').waitFor();
  assert.equal(JSON.parse(await download()).right.configOmissions,null);
  mode='bad-counts';await scan('fixture/expo');await wait('capabilityStatus','Ungültiger Capability-Befund');
  assert.equal(await exportButton.isDisabled(),true);
  mode='normal';await scan('fixture/expo');await wait('capabilityStatus','ausgelassen');
  await el('capCompareB').selectOption('fixture/expo');
  mode='parser-change';await scan('fixture/expo');await wait('capCompareStatus','Unterschiedliche Prüfregeln');
  assert.equal(await exportButton.isDisabled(),true);
  assert.equal(await compare.locator('section').count(),0);
  mode='normal';await scan('fixture/expo');await wait('capCompareStatus','unvollständig');
  await el('capabilityStack').selectOption('Expo');
  assert.equal(await el('capCompareA').inputValue(),'fixture/go');
  assert.equal(await compare.locator('section').count(),3);
  assert.equal(await card('fixture/go').count(),0);
  await el('capabilityHygiene').selectOption('green');
  await el('capabilityResults').getByText('Keine geladenen Befunde passen zu den Filtern.').waitFor();
  await el('capabilityHygiene').selectOption('');
  await el('capabilityStack').selectOption('');
  await el('capabilitySearch').fill('PostgreSQL');
  assert.equal(await el('capabilityResults').locator('article').count(),0);
  await el('capabilitySearch').fill('');
  mode='blocked';await scan('fixture/go');await wait('capabilityStatus','Kontingent erreicht');
  await wait('capCompareStatus','abgewählt');
  assert.equal(await exportButton.isDisabled(),true);
  assert.equal(await el('capCompareA').inputValue(),'');
  assert.equal(await compare.locator('section').count(),0);
  await el('capabilityState').selectOption('stale');
  await card('fixture/go').locator('summary').click();
  assert.equal(await card('fixture/go').getByRole('button',{name:'Match prüfen:',exact:false}).count(),0);
  assert.equal(await card('fixture/expo').count(),0);
  await el('capabilityState').selectOption('');
  mode='invalid';await scan('fixture/go');await wait('capabilityStatus','Ungültiger Capability-Befund');
  assert.equal(await card('fixture/go').getByText('Commit '+'a'.repeat(40)).isVisible(),true);
  mode='manifest';await scan('fixture/go');await wait('capabilityStatus','Root-Manifest');
  mode='missing';await scan('fixture/go');await wait('capabilityStatus','nicht mehr im sichtbaren Inventar');
  assert.equal(await card('fixture/go').getByText('Commit',{exact:false}).count(),0);
  mode='delayed';
  let started=new Promise(ok=>{pending=ok});
  await scan('fixture/go');await started;
  await el('networkTab').click();
  release?.();await el('hubTab').click();
  await wait('capabilityStatus','Abfrage abgebrochen');
  assert.notEqual(await el('capabilityResults').getAttribute('aria-busy'),'true');
  mode='delayed';started=new Promise(ok=>{pending=ok});
  await scan('fixture/go');await started;await el('token').fill('new-session');
  release?.();
  assert.equal(await el('capabilityPanel').isHidden(),true);
  assert.equal(await el('capabilityResults').locator('article').count(),0);
  assert.equal(await el('capCompareB').inputValue(),'');
  assert.equal(await exportButton.isDisabled(),true);
  assert.equal(await compare.locator('section').count(),0);
  assert.deepEqual(errors,[]);assert.deepEqual(outside,[]);
  await context.close();
  console.log('PASS capability review at '+width+'px: cache, partial, filters, manual handoff, comparison, local JSON download, omission reasons and parser-version checks, auth reset, stale and canceled states');
 }
} finally {
 release?.();await browser?.close();
 if(app.exitCode===null&&app.signalCode===null){const exited=once(app,'exit');app.kill('SIGTERM');await exited;}
}
