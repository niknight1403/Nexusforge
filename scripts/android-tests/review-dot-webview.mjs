// Disposable Android fixture only. Exercises the shipped DOT DOM/JS against
// explicit loopback snapshot stubs; it does not authenticate to a real server.
import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { writeFile } from 'node:fs/promises';
import { join } from 'node:path';

const [port, evidence] = process.argv.slice(2);
assert.match(port || '', /^\d{1,5}$/);
const origin = 'https://127.0.0.1:19443';
const endpoint = 'http://127.0.0.1:' + port;
const sleep = ms => new Promise(resolve => setTimeout(resolve, ms));
let target;
for (let i=0; i<30 && !target; i++) {
    try {
        const response = await fetch(endpoint+'/json/list', {signal:AbortSignal.timeout(2000)});
        if (response.ok) target = (await response.json()).find(t => t.type==='page' && t.url===origin+'/');
    } catch { /* WebView target not up yet. */ }
    if (!target) await sleep(250);
}
assert.ok(target?.id && /^[a-zA-Z0-9_-]+$/.test(target.id), 'real loopback Android WebView absent');
const ws = new WebSocket('ws://127.0.0.1:'+port+'/devtools/page/'+target.id);
let serial = 0;
const pending = new Map(), requests = [], errors = [], logFlags = new Set();
ws.addEventListener('message', ({data}) => {
    const m=JSON.parse(data);
    if (m.id) {
        const cb=pending.get(m.id);
        if (!cb) return;
        pending.delete(m.id);
        m.error ? cb.reject(new Error(m.error.message)) : cb.resolve(m.result);
    } else if (m.method==='Network.requestWillBeSent') requests.push(m.params.request.url);
    else if (m.method==='Runtime.exceptionThrown') {
        const d=m.params.exceptionDetails;
        const name=d.exception?.className;
        errors.push({name: /^[a-zA-Z]+Error$/.test(name||'') ? name : 'RuntimeException',
            line:d.lineNumber,column:d.columnNumber});
    } else if (m.method==='Log.entryAdded') {
        const e=m.params.entry;
        if(e.source==='security' && /content security policy/i.test(e.text)) logFlags.add('csp');
    }
});
await new Promise((resolve,reject) => {
    const timer=setTimeout(()=>reject(new Error('WebView DevTools open timed out')),5000);
    ws.addEventListener('open',()=>{clearTimeout(timer);resolve()},{once:true});
    ws.addEventListener('error',()=>{clearTimeout(timer);reject(new Error('WebView DevTools unavailable'))},{once:true});
});
const send = (method,params={}) => new Promise((resolve,reject)=>{
    const id=++serial;
    const timeout=setTimeout(()=>{pending.delete(id);reject(new Error(method+' timed out'))},6500);
    pending.set(id,{resolve:value=>{clearTimeout(timeout);resolve(value)},reject:error=>{clearTimeout(timeout);reject(error)}});
    ws.send(JSON.stringify({id,method,params}));
});
const run=async expression=>{
    const r=await send('Runtime.evaluate',{expression,returnByValue:true});
    assert.ok(!r.exceptionDetails, JSON.stringify(r.exceptionDetails));
    return r.result.value;
};
const wait=async expression=>{
    for(let i=0;i<45;i++){if(await run(expression))return;await sleep(250)}
    throw new Error('DOT state unavailable: '+expression);
};
const click=id=>run('document.getElementById('+JSON.stringify(id)+').click()');
const value=(selector,text)=>run(
    '(()=>{const e=document.querySelector('+JSON.stringify(selector)+'); e.value='+
    JSON.stringify(text)+';e.dispatchEvent(new Event("input",{bubbles:true}));})()'
);
const status = "document.querySelector('#dotResult textarea')?.closest('details')?.querySelector('[role=status]')?.textContent";
const matches = text => wait(status+'.includes('+JSON.stringify(text)+')');
const submit = () => run("Array.from(document.querySelector('#dotResult textarea').closest('details').querySelectorAll('button')).find(e=>e.textContent==='Lokal prüfen').click()");
try {
    await send('Network.enable');
    await send('Runtime.enable');
    await send('Log.enable');
    await send('Page.navigate',{url:origin+'/dot-fixture'});
    await wait("location.pathname==='/dot-fixture' && !!document.getElementById('openDot')");
    assert.equal(await run('isSecureContext && !!crypto.subtle'),true);
    await wait("document.readyState==='complete' && ['openDot','dotLoad','dotWorkspace'].every(id=>typeof document.getElementById(id)?.onclick==='function')");
    await click('openDot');
    await value('#token','android-dot-fixture');
    await click('dotLoad');
    await wait("Array.from(document.querySelectorAll('#dotPortfolio button[data-dot-repo]')).some(e=>e.dataset.dotRepo==='niknight1403/Nexusforge')");
    await run("Array.from(document.querySelectorAll('#dotPortfolio button[data-dot-repo]')).find(e=>e.dataset.dotRepo==='niknight1403/Nexusforge').click()");
    await click('dotWorkspace');
    await wait("!!document.querySelector('#dotResult textarea')");
    await run("document.querySelector('#dotResult textarea').closest('details').open=true");
    await run("const c=document.querySelector('#dot-replay-operation');c.value='portfolio-template-replay';c.dispatchEvent(new Event('change',{bubbles:true}))");
    const report={applied:false,digest_chain_matched:true,expression:'strings.TrimSpace(content)==""',
        lineage_sha256:'1'.repeat(64),patch_sha256:'2'.repeat(64),producer_identity_verified:false,
        publish_allowed:false,reported_test:'isolated_go_test_passed',repository:'niknight1403/Nexusforge',
        revision:'a'.repeat(40),schema:'nexusforge-template-review/v1'};
    const raw=JSON.stringify(report)+'\n', expected=createHash('sha256').update(raw).digest('hex');
    const before=requests.length;
    const card='#dotResult';
    await value(card+' textarea',raw);
    await value(card+' input[type=text]',expected);
    await submit();
    await matches('Vorlagen-Prüfbericht (nur lesend)');
    await matches('Herkunft nicht bestätigt');
    const accepted=await run(status);
    await value(card+' textarea',raw+' ');
    await submit();
    await matches('SHA-256 stimmt nicht');
    const rejected=await run(status);
    assert.deepEqual(requests.slice(before),[],'JSON review must not request the network');
    assert.ok(requests.every(url=>url.startsWith(origin+'/')),'non-loopback WebView request');
    assert.deepEqual(errors,[]);
    const platformAPIs=await run('({replaceChildren:typeof Element.prototype.replaceChildren==="function",objectHasOwn:typeof Object.hasOwn==="function"})');
    const viewport=await run('({width:innerWidth, scroll:document.documentElement.scrollWidth})');
    await writeFile(join(evidence,'dot-webview.json'),JSON.stringify({
        scope:'Android API 30 WebView fixture; actual DOT code and synthetic snapshot/report; no physical device',
        secureContext:true, accepted, rejected, expected, viewport, platformAPIs, networkDuringReview:0, requests,
    },null,2)+'\n');
    console.log('PASS Android TLS WebView verifies pasted DOT JSON locally and rejects modified bytes.');
    await send('Page.navigate',{url:origin+'/'});
    await wait("location.pathname==='/' && document.getElementById('result')?.textContent==='PICKER_READY'");
} catch (error) {
    const state=await run(`(() => ({
        ready:document.readyState,
        handlers:['openDot','dotLoad','dotWorkspace'].map(id=>typeof document.getElementById(id)?.onclick==='function'),
        floatingScripts:document.scripts.length,
        replaceChildren:typeof Element.prototype.replaceChildren==='function',
        objectHasOwn:typeof Object.hasOwn==='function',
        sessionStorageAvailable:(()=>{try{return !!sessionStorage}catch{return false}})(),
        portfolioBusy:document.getElementById('dotPortfolio')?.getAttribute('aria-busy')==='true',
        repositoryButtons:document.querySelectorAll('#dotPortfolio button[data-dot-repo]').length,
    }))()`).catch(()=>null);
    const diagnostic={state,errors,logFlags:[...logFlags],portfolioRequested:requests.some(u=>u.startsWith(origin+'/api/dot/portfolio'))};
    await writeFile(join(evidence,'dot-webview-diagnostic.json'),JSON.stringify(diagnostic,null,2)+'\n');
    console.error('DOT WebView diagnostic:',JSON.stringify(diagnostic));
    throw error;
} finally {
    ws.close();
}
