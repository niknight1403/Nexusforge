package server

const indexHTML = `<!doctype html>
<html lang="de"><head><meta name="viewport" content="width=device-width,initial-scale=1"><meta charset="utf-8"><title>NexusForge</title>
<style>body{font-family:system-ui,sans-serif;background:#101827;color:#f5f7ff;max-width:780px;margin:0 auto;padding:20px}h1{letter-spacing:.5px}p{color:#bac6db}.panel{background:#1c2a40;border:1px solid #374763;border-radius:15px;padding:15px;margin:12px 0}input,textarea,button{font:inherit;border-radius:9px;padding:12px;box-sizing:border-box}input,textarea{background:#0d1423;color:#fff;border:1px solid #65748a;width:100%}textarea{min-height:110px}button{background:#5a87fc;color:white;border:0;margin-top:10px;cursor:pointer}button:disabled{opacity:.5}#history{white-space:pre-wrap;overflow-wrap:anywhere}.msg{margin:10px 0;padding:12px;border-radius:9px;background:#293b53}.small{font-size:13px}body{background:#06080d;color:#f8fafc;padding-bottom:90px} .panel{background:#101624;border-color:#263448} button{background:#00f0ff;color:#06080d;font-weight:650} button:focus-visible,input:focus-visible{outline:2px solid #8b5cf6;outline-offset:3px} .repo{padding:14px;border:1px solid #273449;border-radius:12px;margin:9px 0;background:#0b0f19;overflow-wrap:anywhere} .repo strong{color:#67e8f9} .repo p{font-size:13px;margin:7px 0} .tabs{position:sticky;bottom:0;background:#101624;display:flex;gap:8px;padding:12px;border:1px solid #263448;border-radius:12px;z-index:2} .tabs button{flex:1;margin:0} [hidden]{display:none!important} #inventoryStatus,#scanStatus{overflow-wrap:anywhere} pre{white-space:pre-wrap;overflow-wrap:anywhere} @media(prefers-reduced-motion:reduce){*{animation:none!important;transition:none!important}}</style></head><body><h1>⚡ NexusForge</h1><p>Mobile Orchestrierungsoberfläche mit automatischem LLM-Fallback.</p><section class="panel"><label>Server-Zugriffstoken (falls eingerichtet)<input id="token" type="password" autocomplete="off"></label><button id="connect">Verbindung prüfen</button><p class="small" id="status">Bereit</p></section><section class="panel" id="projectHub"><h2>Projekt-Hub</h2><p>Repository Intelligence · Live GitHub</p><button id="syncRepos">Projekte synchronisieren</button><p id="inventoryStatus" role="status">Noch nicht synchronisiert</p><label>Projekte suchen<input id="repoSearch" type="search" placeholder="Name, Sprache, Branch"></label><div id="repoList"></div><section id="scanPanel" hidden><h3>Manifest-Analyse</h3><p id="scanStatus" role="status"></p><pre id="scanResult"></pre></section></section><section class="panel" id="chatPanel" hidden><div id="history" aria-live="polite"></div><label>Nachricht<textarea id="prompt" placeholder="Was soll NexusForge entwickeln?"></textarea></label><button id="send">Senden</button></section>
<nav class="tabs" aria-label="Hauptnavigation"><button id="hubTab" aria-pressed="true">Hub</button><button id="chatTab" aria-pressed="false">KI-Chat</button></nav><script>
const $=id=>document.getElementById(id), messages=[];
$('token').value=sessionStorage.getItem('nf-token')||'';
async function request(path,body){let token=$('token').value;sessionStorage.setItem('nf-token',token);const res=await fetch(path,{method:body?'POST':'GET',headers:{'Content-Type':'application/json','X-NexusForge-Token':token},body:body?JSON.stringify(body):undefined});const json=await res.json();if(!res.ok)throw Error(json.error||'HTTP '+res.status);return json}
$('connect').onclick=async()=>{try{const d=await request('/api/providers');$('status').textContent=d.providers.length?d.providers.map(x=>x.name+' ('+x.model+')').join(' → '):'Keine API-Schlüssel eingerichtet';}catch(e){$('status').textContent=e.message}};
$('send').onclick=async()=>{const value=$('prompt').value.trim();if(!value)return;const btn=$('send');btn.disabled=true;const proposed=[...messages,{role:'user',content:value}];try{const d=await request('/api/chat',{messages:proposed});messages.push({role:'user',content:value},{role:'assistant',content:d.content});const box=document.createElement('div');box.className='msg';box.textContent='Du: '+value+'\n\n'+d.provider+': '+d.content;$('history').append(box);$('prompt').value='';$('status').textContent='Route: '+d.provider+' / '+d.model}catch(e){$('status').textContent='Fehler: '+e.message}finally{btn.disabled=false}};

let repositories=[], scanning=false, scanGeneration=0;
function selectTab(hub){$('projectHub').hidden=!hub;$('chatPanel').hidden=hub;$('hubTab').setAttribute('aria-pressed',String(hub));$('chatTab').setAttribute('aria-pressed',String(!hub))}
$('hubTab').onclick=()=>selectTab(true);
$('chatTab').onclick=()=>selectTab(false);
function renderRepos(){
 const list=$('repoList');list.replaceChildren();
 const q=$('repoSearch').value.toLowerCase().trim();
 const filtered=repositories.filter(r=>[r.full_name,r.language,r.default_branch].some(v=>String(v||'').toLowerCase().includes(q)));
 for(const r of filtered){
  const card=document.createElement('article');card.className='repo';
  const title=document.createElement('strong');title.textContent=r.full_name;
  const meta=document.createElement('p');meta.textContent=[r.language||'Sprache unbekannt',r.default_branch||'Branch unbekannt',r.private?'Privat':'Öffentlich',r.archived?'Archiviert':null,r.fork?'Fork':null].filter(Boolean).join(' · ');
  const btn=document.createElement('button');btn.textContent='Manifest analysieren';btn.disabled=scanning;btn.onclick=()=>scanRepo(r);
  card.append(title,meta,btn);list.append(card);
 }
 if(!filtered.length){const p=document.createElement('p');p.textContent='Keine passenden Projekte';list.append(p)}
}
$('repoSearch').oninput=renderRepos;
$('syncRepos').onclick=async()=>{
 const b=$('syncRepos');b.disabled=true;scanGeneration++;scanning=false;repositories=[];$('repoList').replaceChildren();$('scanPanel').hidden=true;$('scanResult').textContent='';$('inventoryStatus').textContent='Synchronisiere GitHub …';
 try{const d=await request('/api/ecosystem/repositories');if(!Array.isArray(d.repositories))throw Error('Ungültige Inventarantwort');repositories=d.repositories;$('inventoryStatus').textContent=repositories.length+' Repositories · '+new Date(d.retrieved_at).toLocaleString('de-DE');renderRepos()}
 catch(e){$('inventoryStatus').textContent='Fehler: '+e.message}
 finally{b.disabled=false}
};
async function scanRepo(r){
 if(scanning)return;scanning=true;const generation=++scanGeneration;renderRepos();$('scanPanel').hidden=false;$('scanStatus').textContent='Analysiere '+r.full_name+' …';$('scanResult').textContent='';
 try{const d=await request('/api/ecosystem/scan?repository='+encodeURIComponent(r.full_name));if(generation!==scanGeneration)return;$('scanStatus').textContent=d.repository+' · '+d.revision;$('scanResult').textContent=d.manifest_found?JSON.stringify(d.analysis,null,2):'package.json nicht verfügbar (fehlt oder Zugriff nicht möglich).'}
 catch(e){if(generation===scanGeneration)$('scanStatus').textContent='Fehler: '+e.message}
 finally{if(generation===scanGeneration){scanning=false;renderRepos()}}
}
</script></body></html>`
