import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { createServer } from 'node:http';
import { once } from 'node:events';
import { createRequire } from 'node:module';

const { chromium }=createRequire(import.meta.url)(process.env.PLAYWRIGHT_MODULE||'playwright');
const source=await readFile(new URL('../internal/server/ui.go',import.meta.url),'utf8');
const shell=/const indexHTML = \`([\s\S]*)\`\s*$/.exec(source)?.[1];
assert.ok(shell);
const [atlasCSS, atlasSVG] = await Promise.all(['atlas.css', 'atlas.svg'].map(
 file => readFile(new URL('../internal/server/ui/' + file, import.meta.url), 'utf8')
));
const html=shell.replace('/* ATLAS_STYLE */',()=>atlasCSS).replace('<!-- ATLAS_ART -->',()=>atlasSVG);
const names=['fixture/alpha','fixture/beta','fixture/gamma','fixture/delta','fixture/epsilon'];
const revision='a'.repeat(40);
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
 const context=await browser.newContext({viewport:{width:390,height:844},isMobile:true,hasTouch:true});
 const outside=[],errors=[];
 await context.route('**/*',route=>{
  if(new URL(route.request().url()).origin===origin)return route.continue();
  outside.push(route.request().url());return route.abort();
 });
 const page=await context.newPage();page.on('pageerror',e=>errors.push(e.message));
 page.setDefaultTimeout(5000);
 const el=id=>page.locator('#'+id);
 // Die UI versendet strenge CSP (`script-src` ohne `unsafe-eval`).
 // Playwrights waitForFunction wertet Prädikate im Seitenkontext aus und
 // scheidet unter dieser CSP aus; der Side-Status wird daher vom Knoten
 // aus über textContent abgefragt, ohne Funktionseinschleusung.
 const waitForText=async(locator,value,timeoutMs=5000)=>{const deadline=Date.now()+timeoutMs;let last='';while(Date.now()<deadline){last=await locator.textContent();if(last.includes(value))return;await new Promise(resolve=>setTimeout(resolve,100))}throw new Error(`Status "${value}" nicht erreicht; zuletzt: ${JSON.stringify(last)}`)};
 const status=(id,t)=>waitForText(el(id),t);
 await page.goto(origin);
 await el('openDot').click();
 assert.equal(await el('dotHeading').evaluate(n=>n===document.activeElement),true);
 await el('dotLoad').click();
 await status('dotPortfolioStatus','Zugriff verweigert');
 await el('token').fill('browser-fixture');await el('dotLoad').click();
 await status('dotPortfolioStatus','5 sichtbare');
 const choose=(name)=>page.getByRole('button',{name:'Für DOT auswählen: '+name});
 assert.deepEqual(await page.evaluate(()=>[innerWidth,document.documentElement.scrollWidth]),[390,390]);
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
 await el('dotWorkspace').click();await status('dotActionStatus','Snapshots bereit');
 assert.deepEqual(seen[1],['/api/dot/workspace',{repositories:names.slice(0,3)}]);
 const first=el('dotResult').locator('article').first();
 await first.getByText('Dateibaum (1 Dateipfade)').click();
 await first.getByText('go.mod · 48 Bytes').waitFor();
 await first.getByText('improvement · Document setup').click();
 assert.equal(await first.getByRole('textbox',{name:'Spec-Kit-Spezifikation'}).inputValue(),'# SPEC fixture');
 assert.equal(await first.getByRole('textbox',{name:'Spec-Kit-Aufgaben'}).inputValue(),'# TASKS fixture');
 assert.equal(await page.evaluate(()=>globalThis.dotXss),undefined);
 delayed=true;
 const requestStarted=new Promise(ok=>{started=ok});
 await el('dotWorkspace').click();await requestStarted;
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
 await el('closeDot').click();
 assert.equal(await el('dotPanel').isHidden(),true);
 assert.equal(await el('openDot').evaluate(n=>n===document.activeElement),true);
 assert.deepEqual(errors,[]);assert.deepEqual(outside,[]);
 console.log('PASS DOT UI at 390px: 401/429, selection and pagination, cleanup dry-run, snapshots/spec handoff, privacy on token changes; local fixtures only');
}finally{
 release?.();await browser?.close();
 await new Promise(ok=>server.close(ok));
}
