package server

import (
	_ "embed"
	"strings"
)

//go:embed ui/atlas.css
var atlasCSS string

//go:embed ui/atlas.svg
var atlasSVG string

// Only build-time assets are inserted. No project data enters these slots.
var renderedIndexHTML = strings.NewReplacer(
	"/* ATLAS_STYLE */", atlasCSS,
	"<!-- ATLAS_ART -->", atlasSVG,
).Replace(indexHTML)

const indexHTML = `<!doctype html>
<html lang="de"><head><meta name="viewport" content="width=device-width,initial-scale=1"><meta charset="utf-8"><title>NexusForge</title>
<style>body{font-family:system-ui,sans-serif;background:#101827;color:#f5f7ff;max-width:780px;margin:0 auto;padding:20px}h1{letter-spacing:.5px}p{color:#bac6db}.panel{background:#1c2a40;border:1px solid #374763;border-radius:15px;padding:15px;margin:12px 0}input,textarea,button{font:inherit;border-radius:9px;padding:12px;box-sizing:border-box}input,textarea{background:#0d1423;color:#fff;border:1px solid #65748a;width:100%}textarea{min-height:110px}button{background:#5a87fc;color:white;border:0;margin-top:10px;cursor:pointer}button:disabled{opacity:.5}#history{white-space:pre-wrap;overflow-wrap:anywhere}.msg{margin:10px 0;padding:12px;border-radius:9px;background:#293b53}.small{font-size:13px}body{background:#06080d;color:#f8fafc;padding-bottom:90px} .panel{background:#101624;border-color:#263448} button{background:#00f0ff;color:#06080d;font-weight:650} button:focus-visible,input:focus-visible,#scanHeading:focus{outline:2px solid #8b5cf6;outline-offset:3px} .repo{padding:14px;border:1px solid #273449;border-radius:12px;margin:9px 0;background:#0b0f19;overflow-wrap:anywhere} .repo strong{color:#67e8f9} .repo p{font-size:13px;margin:7px 0} .tabs{position:sticky;bottom:0;background:#101624;display:flex;gap:8px;padding:12px;border:1px solid #263448;border-radius:12px;z-index:2} .tabs button{flex:1;margin:0} [hidden]{display:none!important} #inventoryStatus,#scanStatus{overflow-wrap:anywhere} pre{white-space:pre-wrap;overflow-wrap:anywhere} @media(prefers-reduced-motion:reduce){*{animation:none!important;transition:none!important}}#networkCanvas{width:100%;height:auto;min-height:260px;background:#04050a;border:1px solid #263448;border-radius:12px;touch-action:pan-y}#networkCanvas text{fill:#e2e8f0;font-size:10px;pointer-events:none}#networkCanvas g[role=button]{cursor:pointer}#networkCanvas g[role=button]:focus{outline:none}#networkCanvas g[role=button]:focus circle{stroke:#fff;stroke-width:3}.networkControls{display:flex;flex-wrap:wrap;gap:8px;align-items:center}.networkControls button{margin:0}.networkControls select{font:inherit;background:#101624;color:#f8fafc;padding:10px;max-width:100%}.tabs button[aria-pressed=true]{box-shadow:inset 0 -3px #8b5cf6}.networkLegend{font-size:12px;color:#94a3b8} #matchForm label{display:block;margin:10px 0}#matchForm select{display:block;width:100%;padding:12px;background:#0b0f19;color:#f8fafc;border:1px solid #475569;border-radius:8px;font:inherit}.tabs{flex-wrap:wrap}.tabs button{min-width:65px}
#dotPanel{background:#090b12;border-color:#26394b}#dotPanel button,#openDot{min-height:44px}
#dotPanel .dotAlt{background:#f9a8d4}#dotPanel .dotOps{display:flex;flex-wrap:wrap;gap:8px;align-items:center}
#dotPanel h2:focus,#dotPanel summary:focus-visible,#openDot:focus-visible{outline:2px solid #f9a8d4;outline-offset:3px}
#dotPanel details{margin:10px 0}#dotPanel summary{min-height:44px;display:list-item;padding-top:8px;box-sizing:border-box;cursor:pointer}
#dotPanel code,#dotPanel .dotList{overflow-wrap:anywhere}#dotPanel textarea{min-height:110px}
#dotSelection li{display:flex;flex-wrap:wrap;align-items:center;gap:8px;overflow-wrap:anywhere}
#dotSelection li button{margin:0 0 4px}#dotPanel .dotMeta{color:#f9a8d4}
/* Design studio */
.designStudio{border-color:#334155;background:linear-gradient(135deg,#111827,#0b1020)}
.designStudio summary{cursor:pointer;min-height:44px;display:flex;align-items:center;justify-content:space-between}
.designGrid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:10px;margin-top:12px}
.designCard{position:relative;margin:0;padding:13px;background:#0b0f19;border:1px solid #334155;border-radius:14px;color:#f8fafc;text-align:left;cursor:pointer;min-height:126px}
.designCard:hover,.designCard:focus-visible{border-color:#67e8f9;box-shadow:0 0 0 2px #67e8f933}
.designCard[aria-pressed=true]{border-color:#a78bfa;box-shadow:inset 0 0 0 1px #a78bfa}
.designCard strong{display:block;color:#67e8f9;margin-bottom:5px}.designCard p{font-size:12px;line-height:1.35;margin:0;color:#b9c5d8}
.designSwatch{display:flex;gap:4px;margin-bottom:10px}.designSwatch i{display:block;width:22px;height:7px;border-radius:99px;background:#67e8f9}.designSwatch i:nth-child(2){background:#a78bfa}.designSwatch i:nth-child(3){background:#f9a8d4}
.workspaceBar{display:grid;gap:12px;border-color:#7c3aed;background:linear-gradient(135deg,#15102a,#0c1524)}
.workspaceBar .eyebrow{font-size:11px;letter-spacing:.14em;text-transform:uppercase;color:#c4b5fd}.workspaceBar h2{margin:4px 0}.workspaceBar p{margin:3px 0}
.swarmGrid{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:7px}.swarmAgent{padding:9px;border:1px solid #334155;border-radius:10px;background:#0a0e18;font-size:12px}.swarmAgent b{display:block;color:#67e8f9;margin-bottom:3px}.swarmAgent span{color:#94a3b8}
#workspaceAnalyze{margin:0}.workspaceActions{display:flex;gap:8px;flex-wrap:wrap;align-items:center}.workspaceActions button{margin:0}.swarmActivity{display:grid;gap:6px;margin:0;padding:0;list-style:none}.swarmActivity li{display:flex;align-items:center;gap:8px;padding:8px 10px;border:1px solid #253247;border-radius:9px;background:#0a0e18;font-size:12px}.swarmDot{width:8px;height:8px;border-radius:50%;background:#64748b;flex:none}.swarmDot.ready{background:#34d399}.swarmDot.active{background:#fbbf24;box-shadow:0 0 0 4px #fbbf2433}.swarmDot.proposal{background:#a78bfa}.memoryMeta{display:flex;justify-content:space-between;gap:8px;align-items:center}.memoryMeta label{flex:1}.memoryTools{display:flex;gap:8px;flex-wrap:wrap}.memoryTools button{margin:0}
body[data-design=command]{background:#070b12}
body[data-design=nebula]{background:radial-gradient(circle at 70% 0,#19214b,#06080d 55%)}
body[data-design=glass]{background:linear-gradient(135deg,#07131a,#111827)}body[data-design=glass] .panel{backdrop-filter:blur(12px)}
body[data-design=mono]{font-family:ui-monospace,SFMono-Regular,Menlo,monospace;background:#050505}body[data-design=mono] .panel,body[data-design=mono] .tabs{border-radius:3px}
body[data-design=aurora]{background:linear-gradient(135deg,#08131a,#15102a 55%,#090b12)}
@media(max-width:520px){.designGrid,.swarmGrid{grid-template-columns:1fr}.workspaceActions button{flex:1}}


.capabilityFilters{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:8px}.capabilityFilters label{min-width:0}
.capabilityFilters select{width:100%;min-height:44px;background:#0d1423;color:#f8fafc;border:1px solid #65748a;border-radius:9px;font:inherit;padding:5px}
.capabilityFilters select:focus-visible,#capabilityHeading:focus,.capabilityCard summary:focus-visible{outline:2px solid #67e8f9;outline-offset:3px}
#capabilityPanel{padding:10px 0}.capabilityCard h4{margin:0 0 5px;color:#67e8f9}
.capabilityCard summary,#capabilityPanel button,.capabilityAction{min-height:44px}.capabilityCard summary{cursor:pointer;padding:9px 0;box-sizing:border-box}
.capabilityBadge{color:#f9a8d4}.capabilityCommit{font-family:monospace}
@media(max-width:360px){.capabilityFilters{grid-template-columns:minmax(0,1fr)}}
.capabilityCompare{margin:12px 0;border-top:1px solid #263448;padding-top:6px;overflow-wrap:anywhere}
.capabilityCompare summary{min-height:44px;cursor:pointer;padding:9px 0;box-sizing:border-box}
.capabilityCompare summary:focus-visible{outline:2px solid #67e8f9;outline-offset:3px}
.capabilityCompareGroup h5{font-size:1rem;margin:0;color:#67e8f9}
.capabilityCompareGroup ul{padding-left:22px;margin-bottom:0}

/* ATLAS_STYLE */
</style></head><body>
<header class="atlasHero">
<!-- ATLAS_ART -->
<div><p class="atlasWordmark">Orbit Atlas</p><h1>NexusForge</h1><p class="atlasSubtitle">Dein Cockpit für Code und Projekte</p></div>
<button id="designStudioToggle" class="atlasSecondary" type="button" aria-expanded="false">Design wählen</button>
</header>
<details class="panel designStudio" id="designStudio" hidden><summary><span><strong>6 Hub-Layouts</strong><br><span class="small">Wähle eine Anordnung. Die Auswahl wird nur in diesem Browser gespeichert.</span></span><span id="designCurrent">Orbit Atlas</span></summary><div class="designGrid" role="list" aria-label="Designvarianten">
<button class="designCard" data-design-choice="orbit" aria-pressed="true" type="button"><span class="designSwatch"><i></i><i></i><i></i></span><strong>Orbit Atlas</strong><p>Projektkarten, ruhige Navigation und Fokus auf den Repository-Hub.</p></button>
<button class="designCard" data-design-choice="command" aria-pressed="false" type="button"><span class="designSwatch"><i></i><i></i><i></i></span><strong>Command Deck</strong><p>Dichte Steuerzentrale für Status, Aktionen und schnelle Shortcuts.</p></button>
<button class="designCard" data-design-choice="nebula" aria-pressed="false" type="button"><span class="designSwatch"><i></i><i></i><i></i></span><strong>Nebula Grid</strong><p>Leuchtende Projektgruppen mit stärkerem Überblick über viele Repositories.</p></button>
<button class="designCard" data-design-choice="glass" aria-pressed="false" type="button"><span class="designSwatch"><i></i><i></i><i></i></span><strong>Glass Forge</strong><p>Weiche Schichten, großzügige Karten und ein reduzierter Analysefluss.</p></button>
<button class="designCard" data-design-choice="mono" aria-pressed="false" type="button"><span class="designSwatch"><i></i><i></i><i></i></span><strong>Monochrome Terminal</strong><p>Technische Darstellung für Logs, Commits und Agentenstatus.</p></button>
<button class="designCard" data-design-choice="aurora" aria-pressed="false" type="button"><span class="designSwatch"><i></i><i></i><i></i></span><strong>Aurora Canvas</strong><p>Helle Akzente, größere Inhalte und ein kreativer Projektstart-Hub.</p></button>
</div></details>
<details class="panel orbitAccess" id="orbitAccess" open><summary>Serververbindung</summary><label>Server-Zugriffstoken (falls eingerichtet)<input id="token" type="password" autocomplete="off"></label><button id="connect">Verbindung prüfen</button><p class="small" id="status" role="status">Bereit</p><p class="small" id="modelEvidence" role="status"></p><p class="small" id="catalog" role="status">Hunter-Katalog: nicht geprüft</p></details>
<section class="panel" id="projectHub"><div class="atlasHubHeading"><h2>Projekte</h2></div><label class="orbitSearch">Repository suchen<input id="repoSearch" type="search" placeholder="Name, Sprache, Branch"></label><div class="orbitHubActions"><button id="openDot" class="atlasSecondary" type="button" aria-label="Portfolio &amp; DOT öffnen">Portfolio &amp; DOT</button><button id="syncRepos" aria-label="Projekte synchronisieren">Synchronisieren</button></div><p id="inventoryStatus" role="status">Noch nicht synchronisiert</p><section id="scanPanel" aria-labelledby="scanHeading" hidden><h3 id="scanHeading" tabindex="-1">Manifest-Analyse</h3><p id="scanStatus" role="status"></p><div id="scanResult" role="region" aria-label="Ergebnisse der Manifest-Analyse" aria-busy="false"></div></section><section id="capabilityPanel" aria-labelledby="capabilityHeading" hidden>
<h3 id="capabilityHeading" tabindex="-1">Capability-Befunde</h3>
<p>GitHub-Dateisignale am jeweiligen Commit. Keine geprüften Integrationen. Bis zu 100 Befunde in dieser Sitzung.</p>
<div class="capabilityFilters">
<label>Befunde suchen<input id="capabilitySearch" type="search" maxlength="160" placeholder="Projekt/Signal"></label>
<label>Stack<select id="capabilityStack"><option value="">Alle Stacks</option></select></label>
<label>Evidenzstatus<select id="capabilityState"><option value="">Alle Status</option><option value="valid">Dateibaum geprüft</option><option value="partial">Teilweise gelesen</option><option value="stale">Vorheriger Stand</option><option value="unavailable">Nicht verfügbar</option></select></label>
<label>Hygiene<select id="capabilityHygiene"><option value="">Alle Stufen</option><option value="green">Grün</option><option value="warn">Hinweis</option><option value="fail">Prüfen</option></select></label>
</div>
<button id="capabilityCancel" type="button" hidden>Abfrage abbrechen</button>
<p id="capabilityStatus" role="status"></p><p id="capabilityCount" role="status"></p>
<details id="capCompare" class="capabilityCompare"><summary>Befunde vergleichen</summary>
<div class="capabilityFilters">
<label>Erstes Projekt<select id="capCompareA" disabled><option value="">Projekt wählen</option></select></label>
<label>Zweites Projekt<select id="capCompareB" disabled><option value="">Projekt wählen</option></select></label>
</div><p id="capCompareStatus" role="status">Lade mindestens zwei aktuelle Capability-Befunde.</p>
<div id="capCompareResults" role="region" aria-label="Ergebnis des Projektvergleichs"></div>
<button id="capCompareExport" type="button" aria-describedby="capCompareExportNote" disabled>Vergleich als JSON herunterladen</button>
<p id="capCompareExportNote" class="small">Nur lokaler Download. Die Datei enthält Projektnamen, auch von privaten Repos.</p>
<p id="capCompareExportStatus" role="status"></p></details>
<div id="capabilityResults"></div></section><div class="atlasPageBar"><p id="repoPageStatus" role="status"></p><div class="networkControls" id="repoPages" aria-label="Projektseiten" hidden><button type="button" id="repoPrevious">Zurück</button><button type="button" id="repoNext">Weiter</button></div></div><div id="repoList"></div></section><section class="panel" id="matchPanel" hidden><h2>Integration Factory</h2><p>Manifestbasierte Untersuchungsvorschläge, keine bestätigten Integrationen.</p><div id="matchForm"><label>Quellprojekt<select id="matchSource"></select></label><label>Zielprojekt<select id="matchTarget"></select></label><label>Benötigte Fähigkeit<select id="matchNeed"><option value="event-stream-queue">Queues und Streams</option><option value="tool-integration">MCP Tools</option><option value="telemetry-health-check">Monitoring</option><option value="api-interface">API-Schnittstelle</option><option value="payment-integration">Payment-Integration</option><option value="audio-media">Audio und Medien</option><option value="hardware-audio-media">MIDI und Hardware</option></select></label><button id="findMatches" aria-describedby="matchStatus">Kandidaten analysieren</button></div><p id="matchStatus" role="status">Synchronisiere zuerst den Hub.</p><div id="matchResults" role="region" aria-label="Ergebnisse der Kandidatenanalyse" aria-busy="false"></div><h3>Roadmap</h3><button id="refreshRoadmap">Gespeicherte Aufgaben laden</button><p id="roadmapStatus" role="status">Noch nicht geladen</p><p id="roadmapSaveStatus" role="status"></p><button type="button" id="roadmapRetry" aria-describedby="roadmapSaveStatus" hidden>Denselben Auftrag erneut versuchen</button><label>Gespeicherte Aufgaben suchen<input id="roadmapSearch" type="search" placeholder="Projekt, Kategorie oder Revision"></label><p id="roadmapPageStatus" role="status"></p><div class="networkControls" id="roadmapPages" aria-label="Roadmap-Seiten" hidden><button type="button" id="roadmapPrevious">Zurück</button><button type="button" id="roadmapNext">Weiter</button></div><div id="roadmapList"></div><h3>Prompt-Export</h3><textarea id="exportPrompt" readonly aria-label="Exportierter Entwicklungsauftrag" aria-describedby="exportOrigin exportStatus exportFreshness"></textarea><button id="copyPrompt" disabled>Prompt kopieren</button><button id="handoffChat" disabled>In KI-Chat übernehmen</button><p id="exportOrigin"></p><p id="exportStatus" role="status"></p><p id="exportFreshness" role="status" hidden></p></section><section class="panel" id="networkPanel" hidden><h2>Neural Constellation</h2><p>Räumliche 2D-Projektion · Gruppierung nach GitHub-Sprache, keine erfundenen Abhängigkeiten.</p><label>Projekt in der Konstellation suchen<input id="networkSearch" type="search" placeholder="Organisation, Name oder Branch"></label><div class="networkControls"><label>Sprache <select id="networkLanguage"><option value="">Alle</option></select></label><button id="zoomIn" aria-label="Vergrößern">+</button><button id="zoomOut" aria-label="Verkleinern">−</button><button id="resetNetwork">Reset</button><button id="networkListToggle" aria-pressed="false">Liste</button></div><p id="networkStatus" role="status">Synchronisiere zuerst im Hub.</p><svg id="networkCanvas" viewBox="0 0 640 480" role="group" aria-label="Projektkonstellation"></svg><div id="networkList" hidden></div><div class="networkControls" id="networkPages" hidden aria-label="Projektlistenseiten"><button id="networkPrevious" type="button">Zurück</button><button id="networkNext" type="button">Weiter</button></div><div class="repo" id="networkDetail" hidden><strong id="networkName"></strong><p id="networkMeta"></p><button id="networkInspect">Im Hub analysieren</button></div><p class="networkLegend">Farben unterscheiden Sprachgruppen. Keine Linie stellt eine ungeprüfte Integration dar.</p></section><section class="panel" id="chatPanel" hidden><section class="panel workspaceBar" id="workspaceBar" hidden aria-labelledby="workspaceHeading"><div><span class="eyebrow">Entwicklungs-Workspace</span><h2 id="workspaceHeading">Repository auswählen</h2><p id="workspaceStatus" role="status">Wähle ein Repository im Hub.</p></div><div class="swarmGrid" aria-label="Analyse-Rollen"><div class="swarmAgent"><b>Scout</b><span>Repository-Struktur</span></div><div class="swarmAgent"><b>Architect</b><span>Capabilities &amp; Risiken</span></div><div class="swarmAgent"><b>Builder</b><span>Plan, Tests &amp; nächste Schritte</span></div></div><ul class="swarmActivity" aria-label="Swarm-Arbeitsstatus"><li><span class="swarmDot ready" aria-hidden="true"></span><strong>Lesender Befund</strong><span>keine GitHub-Änderung</span></li><li><span class="swarmDot proposal" aria-hidden="true"></span><strong>Vorschlag</strong><span>revisionsgebunden</span></li><li><span class="swarmDot" id="swarmExecutionDot" aria-hidden="true"></span><strong>Executor</strong><span id="swarmExecutionStatus">nicht aktiviert</span></li></ul><div class="memoryMeta"><label>Projektgedächtnis<textarea id="workspaceMemory" rows="3" maxlength="12000" placeholder="Entscheidungen, Ziele, offene Punkte …"></textarea></label></div><div class="memoryTools"><button id="workspaceSaveMemory" type="button">Gedächtnis speichern</button><button id="workspaceClearMemory" type="button" class="atlasSecondary">Gedächtnis löschen</button><button id="workspaceExportMemory" type="button" class="atlasSecondary">Gedächtnis exportieren</button><span id="workspaceMemoryStatus" class="small" role="status"></span></div><div class="workspaceActions"><button id="workspaceAnalyze" type="button">Analyse im Hub starten</button><button id="workspaceNew" type="button" class="atlasSecondary">Neues Projekt vorbereiten</button></div></section><div id="history" role="log" aria-label="Chatverlauf"></div><button type="button" id="exportChat" disabled>Chatverlauf als Text speichern</button><label>Nachricht<textarea id="prompt" aria-describedby="chatShortcut" placeholder="Was soll NexusForge entwickeln?"></textarea></label><p class="small" id="chatShortcut">Strg+Enter oder ⌘+Enter sendet. Enter schreibt eine neue Zeile.</p><button id="send" aria-describedby="chatStatus">Senden</button> <button type="button" id="cancelChat" aria-describedby="chatStatus" hidden>Antwort abbrechen</button><p id="chatStatus" role="status"></p><p id="chatContextStatus" role="status"></p></section>
<section class="panel" id="dotPanel" hidden aria-labelledby="dotHeading">
<h2 id="dotHeading" tabindex="-1">Portfolio &amp; DOT</h2>
<p>GitHub-Analyse, Aufräumvorschau und lesende Projekt-Snapshots. Kein Terminal und keine GitHub-Änderungen.</p>
<div class="dotOps"><button id="closeDot" type="button" class="dotAlt">Zurück zum Hub</button><button id="dotLoad" type="button">Portfolio laden</button></div>
<p id="dotPortfolioStatus" role="status">Portfolio noch nicht geladen.</p><div id="dotPortfolio"></div>
<div class="dotOps" id="dotPages" hidden aria-label="Portfolio-Seiten"><button id="dotPrevious" type="button">Zurück</button><button id="dotNext" type="button">Weiter</button></div>
<h3>Projekt-Auswahl</h3><p id="dotSelectionStatus" role="status">0 von 3 ausgewählt.</p><ul id="dotSelection"></ul>
<div class="dotOps"><button id="dotPlan" type="button" disabled>Aufräumvorschau erstellen</button><button id="dotWorkspace" type="button" disabled>DOT-Snapshots laden</button></div>
<p id="dotActionStatus" role="status"></p><div id="dotResult"></div>
</section>
<div class="orbitDock"><button id="orbitPrepare" type="button" hidden>Auftrag vorbereiten <span aria-hidden="true">→</span></button><nav class="tabs" aria-label="Hauptnavigation"><button id="hubTab" aria-pressed="true"><svg aria-hidden="true" focusable="false" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/></svg><span>Projekte</span></button><button id="matchTab" aria-pressed="false"><svg aria-hidden="true" focusable="false" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><rect x="4" y="5" width="16" height="16" rx="3"/><path d="M9 5V3m6 2V3M8 11h8m-8 5h5"/></svg><span>Aufträge</span></button><button id="networkTab" aria-pressed="false"><svg aria-hidden="true" focusable="false" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="5" r="2"/><circle cx="5" cy="18" r="2"/><circle cx="19" cy="18" r="2"/><path d="m11 7-5 9m7-9 5 9M7 18h10"/></svg><span>Netzwerk</span></button><button id="chatTab" aria-pressed="false"><svg aria-hidden="true" focusable="false" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round"><path d="M21 11a7 7 0 0 1-7 7h-5l-5 3 1-5a7 7 0 0 1 6-12h3a7 7 0 0 1 7 7Z"/><path d="M9 11h6"/></svg><span>KI-Chat</span></button></nav></div><script>
const $=id=>document.getElementById(id), messages=[];
const designNames={orbit:'Orbit Atlas',command:'Command Deck',nebula:'Nebula Grid',glass:'Glass Forge',mono:'Monochrome Terminal',aurora:'Aurora Canvas'};
function applyDesign(name){const selected=designNames[name]?name:'orbit';document.body.dataset.design=selected;localStorage.setItem('nf-design',selected);$('designCurrent').textContent=designNames[selected];document.querySelectorAll('[data-design-choice]').forEach(card=>card.setAttribute('aria-pressed',String(card.dataset.designChoice===selected)));}
applyDesign(localStorage.getItem('nf-design')||'orbit');
$('designStudioToggle').onclick=()=>{const panel=$('designStudio');panel.hidden=!panel.hidden;panel.open=!panel.hidden;$('designStudioToggle').setAttribute('aria-expanded',String(!panel.hidden));if(!panel.hidden)panel.querySelector('summary').focus()};
document.querySelectorAll('[data-design-choice]').forEach(card=>card.onclick=()=>applyDesign(card.dataset.designChoice));
let hunterCatalogRequest=null;
function resetHunterCatalog(){
 hunterCatalogRequest?.abort();hunterCatalogRequest=null;
 $('catalog').textContent='Hunter-Katalog: nicht geprüft';
}
async function refreshHunterCatalog(){
 if(hunterCatalogRequest||!$('token').value||document.hidden)return;
 const ctrl=new AbortController(), gen=accessGeneration;hunterCatalogRequest=ctrl;
 const current=()=>hunterCatalogRequest===ctrl&&gen===accessGeneration;
 try{
  const data=await request('/api/hunter/capabilities',undefined,ctrl.signal);
  if(!current())return;
  $('catalog').textContent=data?.status==='ready'&&data.liveVerified===false&&
    typeof data.revision==='string'&&/^[a-f0-9]{64}$/.test(data.revision)&&Number.isInteger(data.routeCount)&&data.routeCount>=0&&data.routeCount<=2000
    ? 'Hunter-Katalog: '+data.routeCount+' Routen · '+data.revision.slice(0,12)+' (nur Metadaten)'
    : data?.status==='not_configured'?'Hunter-Katalog: nicht konfiguriert':'Hunter-Katalog: nicht verfügbar';
 }catch{if(current())$('catalog').textContent='Hunter-Katalog: nicht verfügbar'}
 finally{if(current())hunterCatalogRequest=null}
}

$('token').value=sessionStorage.getItem('nf-token')||'';
async function request(path,body,signal){
 const token=$('token').value, generation=accessGeneration;
 sessionStorage.setItem('nf-token',token);
 const res=await fetch(path,{method:body?'POST':'GET',headers:{'Content-Type':'application/json','X-NexusForge-Token':token},body:body?JSON.stringify(body):undefined,signal});
 const json=await res.json().catch(e=>{if(res.ok)throw e;return null});
 if(generation!==accessGeneration||token!==$('token').value)throw Error('Zugriffstoken wurde geändert');
 if(!res.ok)throw Object.assign(Error(json?.error||'HTTP '+res.status),{status:res.status,code:json?.code});
 return json;
}
let providerCheck=null;
function cancelProviderCheck(){
 const active=providerCheck;providerCheck=null;active?.abort();
}
$('connect').onclick=async()=>{
 cancelProviderCheck();
 const generation=accessGeneration,controller=new AbortController();
 providerCheck=controller;
 const current=()=>generation===accessGeneration&&providerCheck===controller;
 let timedOut=false;
 const deadline=setTimeout(()=>{timedOut=true;controller.abort()},10000);
 try{
  const d=await request('/api/providers',undefined,controller.signal);
  if(!current())return;
  const text=v=>typeof v==='string'&&v.trim().length>0;
  if(d?.evidence!=='configuration_only'||!Array.isArray(d.providers)||d.configured_route_count!==d.providers.length||
   !d.providers.every(p=>text(p?.name)&&text(p.model))){
   $('status').textContent='Modellkonfiguration nicht verifiziert: unvollständige Antwort.';
   return;
  }
  $('status').textContent=d.providers.length?'Konfiguriert, noch nicht live geprüft: '+d.providers.map(x=>x.name+' ('+x.model+')').join(' → '):'Keine Modellroute konfiguriert';
 }catch(e){
  if(!current())return;
  if(e.status===401||e.status===403){$('modelEvidence').textContent='';$('status').textContent='Zugriff verweigert. Prüfe den Server-Zugriffstoken.'}
  else $('status').textContent=timedOut?'Zeitlimit der Verbindungsprüfung erreicht. Erneut versuchen.':'Modellkonfiguration konnte nicht geladen werden. Erneut versuchen.';
 }
 finally{clearTimeout(deadline);if(current())providerCheck=null}
};
// Keep the full on-screen conversation, but send only a contiguous suffix
// of complete exchanges that fits both server limits.
function chatPayload(value){
 const encoder=new TextEncoder(), size=text=>encoder.encode(text).byteLength;
 if(size(value)>16000)throw Error('Diese Nachricht ist zu lang.');
 let selected=[{role:'user',content:value}];
 if(size(JSON.stringify({messages:selected}))>65536)throw Error('Diese Nachricht ist zu lang.');
 for(let i=messages.length-2;i>=0&&selected.length+2<=30;i-=2){
  const pair=messages.slice(i,i+2);
  if(pair[0].role!=='user'||pair[1].role!=='assistant'||pair.some(item=>size(item.content)>16000))break;
  const next=[...pair,...selected];
  if(size(JSON.stringify({messages:next}))>65536)break;
  selected=next;
 }
 return {messages:selected};
}
let chatRequest=null;
function resetChatRequest(){
 const active=chatRequest;chatRequest=null;
 active?.abort();
 $('send').disabled=false;$('cancelChat').hidden=true;
}
$('send').onclick=async()=>{
 const prompt=$('prompt'), draft=prompt.value, value=draft.trim(), btn=$('send'), generation=accessGeneration;
 if(!value||btn.disabled)return;
 const status=$('chatStatus'),controller=new AbortController();
 chatRequest=controller;
 let timedOut=false;
 const deadline=setTimeout(()=>{timedOut=true;controller.abort()},60000);
 btn.disabled=true;$('cancelChat').hidden=false;status.textContent='Warte auf Modellantwort …';
 const contextStatus=$('chatContextStatus');contextStatus.textContent='';
 try{
  const payload=chatPayload(value);
  const omitted=(messages.length+1-payload.messages.length)/2;
  const d=await request('/api/chat',payload,controller.signal);
  if(generation!==accessGeneration||chatRequest!==controller)return;
  const nonempty=v=>typeof v==='string'&&v.trim().length>0;
  if(!nonempty(d?.provider)||!nonempty(d.model)||!nonempty(d.content))throw Error('Ungültige Modellantwort.');
  messages.push({role:'user',content:value},{role:'assistant',content:d.content});
  const box=document.createElement('div');box.className='msg';box.textContent='Du: '+value+'\n\n'+d.provider+': '+d.content;
  $('history').append(box);$('exportChat').disabled=false;if(prompt.value===draft)prompt.value='';$('modelEvidence').textContent='Letzte Chat-Antwort dieser Sitzung: '+d.provider+' / '+d.model+'.';
  status.textContent='Antwort von '+d.provider+' ('+d.model+').';
  if(omitted)contextStatus.textContent=omitted===1
   ?'Ein älterer Austausch wurde nicht an das Modell gesendet und bleibt im Verlauf sichtbar.'
   :omitted+' ältere Austausche wurden nicht an das Modell gesendet und bleiben im Verlauf sichtbar.';
 }catch(e){
  if(generation!==accessGeneration||chatRequest!==controller)return;
  status.textContent=timedOut?'Zeitlimit für die Modellantwort erreicht. Der Entwurf bleibt erhalten.':
   e.status===401||e.status===403?'Zugriff verweigert. Prüfe den Server-Zugriffstoken.':
   e.status===503?'Keine Modellroute hat geantwortet. Der Entwurf bleibt erhalten. Erneut senden.':
   e.message==='Diese Nachricht ist zu lang.'?e.message:
   e.message==='Ungültige Modellantwort.'?'Ungültige Modellantwort. Der Entwurf bleibt erhalten.':'Nachricht nicht bestätigt. Der Entwurf bleibt erhalten.';
 }
 finally{clearTimeout(deadline);if(chatRequest===controller){chatRequest=null;btn.disabled=false;$('cancelChat').hidden=true}}
};

$('exportChat').onclick=()=>{
 if(!messages.length)return;
 const text=messages.map(item=>(item.role==='user'?'Du: ':'Assistent: ')+item.content).join('\n\n')+'\n';
 const url=URL.createObjectURL(new Blob([text],{type:'text/plain;charset=utf-8'}));
 const link=document.createElement('a');link.href=url;link.download='nexusforge-chat.txt';
 document.body.append(link);link.click();link.remove();setTimeout(()=>URL.revokeObjectURL(url),1000);
};
$('prompt').addEventListener('keydown',event=>{
 if(event.key!=='Enter'||(!event.ctrlKey&&!event.metaKey)||event.altKey||event.shiftKey||event.isComposing)return;
 event.preventDefault();
 if(!event.repeat)$('send').click();
});
$('cancelChat').onclick=()=>{
 if(!chatRequest)return;
 resetChatRequest();
 $('chatStatus').textContent='Anfrage abgebrochen. Der Entwurf bleibt erhalten.';
 $('send').focus();
};

let repositories=[], scanGeneration=0, activeScan=null, repoPage=0;
const repoPageSize=50;
function cancelScan(){scanGeneration++;activeScan?.controller.abort();activeScan=null;$('scanResult').setAttribute('aria-busy','false')}
function selectTab(tab){if(tab!=='hub'&&!$('projectHub').hidden)cancelCapabilityScan(true);if(tab!=='hub'&&!$('projectHub').hidden&&activeScan){cancelScan();$('scanStatus').textContent='Manifest-Analyse beim Tabwechsel abgebrochen. Erneut starten.'}if(tab!=='match'&&!$('matchPanel').hidden){cancelCandidateOnLeave();cancelRoadmapLoad(true);renderRoadmap()}$('dotPanel').hidden=tab!=='dot';for(const [id,panel,key] of [['hubTab','projectHub','hub'],['chatTab','chatPanel','chat'],['networkTab','networkPanel','network'],['matchTab','matchPanel','match']]){$(panel).hidden=tab!==key;$(id).setAttribute('aria-pressed',String(tab===key))}if(tab==='network')renderNetwork();if(tab==='match')refreshMatchProjects();orbitPrepareState()}
$('hubTab').onclick=()=>selectTab('hub');
$('chatTab').onclick=()=>selectTab('chat');
$('networkTab').onclick=()=>selectTab('network');
let orbitRepoId=null;
function orbitPrepareState(){
 const selected=repositories.find(r=>r.id===orbitRepoId);
 $('orbitPrepare').hidden=$('projectHub').hidden||!selected||selected.archived===true;
}
let workspaceRepoName='';
function memoryKey(repo){return 'nf-memory:'+repo.full_name.toLowerCase()}
function openWorkspace(repo){
 if(!repo||repo.archived===true)return;
 workspaceRepoName=repo.full_name;orbitRepoId=repo.id;$('workspaceBar').hidden=false;$('workspaceHeading').textContent=repo.full_name;$('workspaceStatus').textContent='Bereit. Die Rollen arbeiten mit den lesenden Repository-Befunden und dem folgenden Chatauftrag.';$('workspaceMemory').value=localStorage.getItem(memoryKey(repo))||'';$('workspaceMemoryStatus').textContent=$('workspaceMemory').value?'Gedächtnis aus diesem Browser geladen.':'Noch kein Projektgedächtnis gespeichert.';
 $('prompt').value='Analysiere '+repo.full_name+' und erstelle einen priorisierten Entwicklungsplan. Zeige zuerst Risiken, fehlende Tests und die kleinsten sicheren nächsten Änderungen.';
 selectTab('chat');$('prompt').focus();
}
$('workspaceSaveMemory').onclick=()=>{if(!workspaceRepoName)return;$('workspaceMemory').value=$('workspaceMemory').value.slice(0,12000);localStorage.setItem(memoryKey({full_name:workspaceRepoName}),$('workspaceMemory').value);$('workspaceMemoryStatus').textContent='Gedächtnis lokal gespeichert.'};
$('workspaceClearMemory').onclick=()=>{if(!workspaceRepoName)return;localStorage.removeItem(memoryKey({full_name:workspaceRepoName}));$('workspaceMemory').value='';$('workspaceMemoryStatus').textContent='Gedächtnis gelöscht.';$('workspaceMemory').focus()};
$('workspaceExportMemory').onclick=()=>{if(!workspaceRepoName)return;const text='NexusForge-Projektgedächtnis\nRepository: '+workspaceRepoName+'\n\n'+$('workspaceMemory').value.trim()+'\n';const link=document.createElement('a');link.href=URL.createObjectURL(new Blob([text],{type:'text/plain;charset=utf-8'}));link.download=workspaceRepoName.replace(/[^A-Za-z0-9_.-]+/g,'-')+'-memory.txt';document.body.append(link);link.click();link.remove();setTimeout(()=>URL.revokeObjectURL(link.href),1000);$('workspaceMemoryStatus').textContent='Gedächtnis lokal exportiert.'};
$('workspaceAnalyze').onclick=()=>{const repo=repositories.find(r=>r.id===orbitRepoId);if(!repo)return;selectTab('hub');scanCapabilities(repo);$('capabilityHeading').focus()};
$('workspaceNew').onclick=()=>{selectTab('chat');$('workspaceBar').hidden=false;$('workspaceHeading').textContent='Neues Projekt vorbereiten';$('workspaceStatus').textContent='Projektentwurf im Chat. Repository-Erstellung und Push sind erst nach einer expliziten, revisionsgebundenen Freigabe vorgesehen.';$('prompt').value='Starte ein neues Projekt. Erstelle eine Spezifikation, Architektur, Testplan und einen sicheren GitHub-Repository-Entwurf.';$('prompt').focus()};
$('orbitPrepare').onclick=()=>{
 const selected=repositories.find(r=>r.id===orbitRepoId);
 if(!selected||selected.archived===true||$('projectHub').hidden)return;
 selectTab('match');clearMatchResults(true);
 $('matchTarget').value=selected.full_name;
 if($('matchSource').value===selected.full_name)$('matchSource').value='';
 $('matchStatus').textContent='Ziel übernommen. Quelle und Bedarf für die Analyse wählen.';
 $('matchSource').focus();
};
function renderRepos(){
 const list=$('repoList');list.replaceChildren();
 const q=$('repoSearch').value.toLowerCase().trim();
 const filtered=repositories.filter(r=>[r.full_name,r.language,r.default_branch].some(v=>String(v||'').toLowerCase().includes(q)));
 const last=Math.max(0,Math.ceil(filtered.length/repoPageSize)-1);
 repoPage=Math.min(last,repoPage);
 const offset=repoPage*repoPageSize, rows=filtered.slice(offset,offset+repoPageSize);
 $('repoPages').hidden=last===0;
 $('repoPrevious').disabled=repoPage===0;$('repoNext').disabled=repoPage===last;
 $('repoPageStatus').textContent=filtered.length?'Projekte '+(offset+1)+'–'+(offset+rows.length)+' von '+filtered.length:'';
 const current=rows.find(r=>r.id===orbitRepoId)||rows[0];
 orbitRepoId=current?.id??null;
 for(const r of rows){
  const card=document.createElement('article');card.className='repo orbitRepo';
  const details=document.createElement('details');details.name='orbit-repositories';
  details.open=r.id===orbitRepoId;
  const toggle=document.createElement('summary');
  const title=document.createElement('strong');title.tabIndex=-1;title.textContent=r.full_name;
  const chevron=document.createElement('span');chevron.className='orbitChevron';chevron.setAttribute('aria-hidden','true');
  const repoIcon=document.createElement('span');repoIcon.className='atlasRepoIcon';repoIcon.setAttribute('aria-hidden','true');
  const book=svgEl('svg',{viewBox:'0 0 24 24',fill:'none',stroke:'currentColor','stroke-width':'1.6','stroke-linecap':'round','stroke-linejoin':'round'});
  book.append(svgEl('path',{d:'M5 18V5a2 2 0 0 1 2-2h12v17H7a2 2 0 1 1 0-4h12M9 7h6M9 11h4'}));repoIcon.append(book);
  const identity=document.createElement('div');
  const body=document.createElement('div');body.className='orbitRepoBody';
  const meta=document.createElement('span');meta.className='atlasRepoMeta';meta.textContent=[r.language||'Sprache unbekannt',r.private?'Privat':'Öffentlich',r.archived?'Archiviert':null,r.fork?'Fork':null].filter(Boolean).join(' · ');
  identity.append(title,meta);toggle.append(repoIcon,identity,chevron);
  const facts=document.createElement('dl');facts.className='orbitFacts';
  for(const [key,value] of [['Quell-Branch',r.default_branch||'Unbekannt'],['Patch-Check','Nicht geprüft'],['Live-Runner','Nicht nachgewiesen']]){
   const line=document.createElement('div'), label=document.createElement('dt'), data=document.createElement('dd');
   label.textContent=key;data.textContent=value;line.append(label,data);facts.append(line);
  }
  const btn=document.createElement('button');btn.type='button';btn.textContent='Manifest analysieren';btn.onclick=()=>scanRepo(r);
  const workspace=document.createElement('button');workspace.className='atlasSecondary';workspace.type='button';workspace.textContent='Entwicklungsbereich';workspace.setAttribute('aria-label','Entwicklungsbereich für '+r.full_name);workspace.onclick=()=>openWorkspace(r);
  const graph=document.createElement('button');graph.className='capabilityAction';graph.type='button';graph.textContent='Capability-Befunde';graph.setAttribute('aria-label','Capability-Befunde für '+r.full_name);graph.onclick=()=>scanCapabilities(r);
  details.addEventListener('toggle',()=>{
   if(!details.isConnected)return;
   if(details.open)orbitRepoId=r.id;
   else if(orbitRepoId===r.id)orbitRepoId=null;
   orbitPrepareState();
  });
  const actions=document.createElement('div');actions.className='atlasRepoActions';
  actions.append(btn,workspace,graph);body.append(facts,actions);details.append(toggle,body);card.append(details);list.append(card);
 }
 if(!filtered.length){const p=document.createElement('p');p.textContent='Keine passenden Projekte';list.append(p)}
 orbitPrepareState();
}
$('repoSearch').oninput=()=>{repoPage=0;renderRepos()};
function changeRepoPage(delta){
 repoPage=Math.max(0,repoPage+delta);renderRepos();
 $('repoList').querySelector('strong')?.focus();
}
$('repoPrevious').onclick=()=>changeRepoPage(-1);
$('repoNext').onclick=()=>changeRepoPage(1);
function validInventory(d){
 if(!Array.isArray(d?.repositories)||d.repositories.length>10000||typeof d.retrieved_at!=='string'
    ||!Number.isFinite(Date.parse(d.retrieved_at)))return false;
 const ids=new Set(),names=new Set();
 for(const r of d.repositories){
  if(!Number.isSafeInteger(r?.id)||r.id<1||typeof r.full_name!=='string'
     ||!/^[A-Za-z0-9_.-]+\/[A-Za-z0-9_.-]+$/.test(r.full_name)
     ||r.full_name.split('/').some(part=>part==='.'||part==='..')
     ||['language','default_branch'].some(k=>r[k]!==undefined&&typeof r[k]!=='string'))return false;
  const name=r.full_name.toLowerCase();
  if(ids.has(r.id)||names.has(name))return false;
  ids.add(r.id);names.add(name);
 }
 return true;
}
function replaceInventory(next,keepSaved=false){
 cancelScan();resetCapabilities();repositories=next;selectedRepo=null;orbitRepoId=null;networkPage=0;repoPage=0;
 clearMatchResults(keepSaved);refreshMatchProjects();refreshNetworkLanguages();renderNetwork();renderRepos();
 $('scanPanel').hidden=true;$('scanStatus').textContent='';$('scanResult').textContent='';
}
function clearProjectAccess(){
 $('repoSearch').value='';$('networkSearch').value='';
 replaceInventory([]);clearRoadmapAccess();
 $('inventoryStatus').textContent='Zugriff verweigert. Projekte erneut synchronisieren.';
 $('roadmapStatus').textContent='Zugriff verweigert. Lade die Aufgaben nach erneuter Anmeldung.';
}
let inventoryRequest=null;
function cancelInventoryRefresh(){
 const active=inventoryRequest;inventoryRequest=null;
 active?.abort();
}
$('syncRepos').onclick=async()=>{
 const b=$('syncRepos'), status=$('inventoryStatus'), generation=accessGeneration;
 if(b.disabled)return;
 const controller=new AbortController();
 inventoryRequest=controller;
 let timedOut=false;
 const deadline=setTimeout(()=>{timedOut=true;controller.abort()},35000);
 b.disabled=true;$('repoList').setAttribute('aria-busy','true');status.textContent='Synchronisiere GitHub …';
 try{
  const d=await request('/api/ecosystem/repositories',undefined,controller.signal);
  if(generation!==accessGeneration)return;
  if(!validInventory(d))throw Error('Ungültige Inventarantwort');
  replaceInventory(d.repositories,true);
  status.textContent=repositories.length+' Repositories · '+new Date(d.retrieved_at).toLocaleString('de-DE');
 }catch(e){
  if(generation!==accessGeneration)return;
  if(e.status===401||e.status===403){
   const restoreFocus=document.activeElement===b||document.activeElement===document.body;
   clearProjectAccess();
   status.textContent='Zugriff verweigert. Prüfe den Server-Zugriffstoken.';
   if(restoreFocus)$('token').focus();
  }
  else{
   const hints=new Map([
    ['github_token_missing','Auf dem Server fehlt das GitHub-Lesetoken.'],
    ['github_token_rejected','GitHub lehnt das hinterlegte Lesetoken ab. Der NexusForge-Server-Token wurde akzeptiert.'],
    ['github_access_forbidden','GitHub verweigert den Lesezugriff. Prüfe die Rechte des GitHub-Tokens.'],
    ['github_rate_limited','Das GitHub-Kontingent ist erreicht. Versuche es später erneut.'],
    ['github_timeout','GitHub antwortet nicht rechtzeitig.'],
    ['github_inventory_unavailable','GitHub-Projektliste nicht verfügbar.']
   ]);
   if(['github_token_missing','github_token_rejected','github_access_forbidden'].includes(e.code)){
    replaceInventory([],true);
    status.textContent=hints.get(e.code);
   }else{
    const detail=timedOut?'Zeitlimit der Projektliste erreicht.':e.message==='Ungültige Inventarantwort'?'Ungültige Projektliste.':hints.get(e.code)||'Projekte konnten nicht geladen werden.';
    status.textContent=detail+(repositories.length?' Letzter geladener Stand sichtbar.':'');
   }
  }
 }finally{clearTimeout(deadline);if(inventoryRequest===controller)inventoryRequest=null;if(generation===accessGeneration){b.disabled=false;$('repoList').removeAttribute('aria-busy')}}
};
async function scanRepo(r){
 const name=r.full_name;
 if(activeScan?.name===name){$('scanHeading').focus();return}
 cancelScan();
 const generation=scanGeneration, controller=new AbortController();
 activeScan={name,controller};
 $('scanPanel').hidden=false;$('scanStatus').textContent='Analysiere '+name+' …';$('scanResult').textContent='';$('scanResult').setAttribute('aria-busy','true');$('scanHeading').focus();
 let timedOut=false;
 const deadline=setTimeout(()=>{timedOut=true;controller.abort()},10000);
 try{
  const d=await request('/api/ecosystem/scan?repository='+encodeURIComponent(name),undefined,controller.signal);
  if(generation!==scanGeneration)return;
  renderManifest(name,d);
 }catch(e){
  if(generation!==scanGeneration)return;
  if(e.status===401||e.status===403){
   const restoreFocus=document.activeElement===$('scanHeading');
   clearProjectAccess();
   $('scanPanel').hidden=false;
   $('scanStatus').textContent='Zugriff verweigert. Prüfe den Server-Zugriffstoken.';
   if(restoreFocus)$('token').focus();
  }else $('scanStatus').textContent=timedOut?'Zeitlimit der Manifest-Analyse erreicht. Erneut versuchen.':e.message==='Ungültige Manifest-Antwort'?e.message:'Manifest-Analyse fehlgeschlagen. Erneut versuchen.';
 }finally{clearTimeout(deadline);if(generation===scanGeneration){activeScan=null;$('scanResult').setAttribute('aria-busy','false')}}
}

function renderManifest(name,snapshot){
 const validText=v=>typeof v==='string'&&v.length>0;
 if(!validText(snapshot?.repository)||snapshot.repository.toLowerCase()!==name.toLowerCase()
    ||!validText(snapshot.revision)||!/^[a-f0-9]{40}$/.test(snapshot.revision)
    ||typeof snapshot.manifest_found!=='boolean')throw Error('Ungültige Manifest-Antwort');
 const result=$('scanResult'), content=document.createDocumentFragment();
 const paragraph=text=>{const p=document.createElement('p');p.textContent=text;content.append(p);};
 if(!snapshot.manifest_found){
  paragraph('package.json nicht verfügbar: Datei fehlt oder der Zugriff ist nicht möglich.');
 }else{
  const {stack,evidence}=snapshot.analysis||{};
  if(!Array.isArray(stack)||!stack.every(validText)||!Array.isArray(evidence)
     ||!evidence.every(e=>validText(e?.path)&&validText(e.dependency)&&validText(e.category)))
   throw Error('Ungültige Manifest-Antwort');
  paragraph(stack.length?'Erkannter Stack: '+stack.join(', '):'Kein Stack erkannt.');
  if(evidence.length){
   paragraph('Gefundene Abhängigkeiten sind Hinweise, keine geprüften Integrationen.');
   const list=document.createElement('ul');
   const categories=new Set();
   for(const e of evidence){
    const li=document.createElement('li');li.textContent=e.dependency+' · '+e.category+' ('+e.path+')';list.append(li);categories.add(e.category);
   }
   content.append(list);
   for(const option of $('matchNeed').options){
    if(!categories.has(option.value))continue;
    const action=document.createElement('button');action.type='button';
    action.textContent=option.textContent+' untersuchen';
    action.onclick=()=>openCandidateDraft(snapshot.repository,option.value);
    content.append(action);
   }
  }else{
   paragraph('Manifest vorhanden, aber keine Abhängigkeiten für bekannte Fähigkeiten gefunden.');
  }
 }
 result.replaceChildren(content);
 $('scanStatus').textContent=snapshot.repository+' · '+snapshot.revision;
}
const capabilityRows=new Map();
let capabilityScan=null;
const capabilityState={valid:'Dateibaum geprüft',partial:'Teilweise gelesen',stale:'Vorheriger Stand',unavailable:'Nicht verfügbar'};
const capabilityHygiene={green:'Grün',warn:'Hinweis',fail:'Prüfen'};
const capabilityLabel={
 'container-config':'Container-Konfiguration','ci-github-actions':'GitHub Actions','mobile-expo':'Expo-App',
 'llm-routing':'Modellrouting','postgres-db':'PostgreSQL','payment-integration':'Zahlungsschnittstelle',
 'event-stream-queue':'Queue / Events','event-stream':'Stream','tool-integration':'Werkzeug-Anbindung',
 'telemetry-health-check':'Telemetrie / Health','audio-media':'Audio / Medien','hardware-audio-media':'Audio-Hardware',
 'api-interface':'API-Schnittstelle','python-pep621':'Python-Projekt (PEP 621)','python-poetry':'Poetry',
 'python-pytest-config':'Pytest-Konfiguration','ci-node-toolchain':'Node in CI','ci-go-toolchain':'Go in CI',
 'ci-android-toolchain':'Android in CI','android-application-plugin':'Android-App-Plugin','android-kotlin-plugin':'Kotlin-Android-Plugin'
};
function resetCapabilities(){
 cancelCapabilityScan(false);capabilityRows.clear();
 $('capabilityPanel').hidden=true;$('capabilityStatus').textContent='';
 $('capCompare').open=false;
 for(const id of ['capabilitySearch','capabilityState','capabilityHygiene','capabilityStack','capCompareA','capCompareB'])$(id).value='';
 renderCapabilities();
}
function cancelCapabilityScan(note){
 if(!capabilityScan)return;
 const active=capabilityScan;capabilityScan=null;active.controller.abort();
 $('capabilityResults').removeAttribute('aria-busy');
 $('capabilityCancel').hidden=true;
 if(note)$('capabilityStatus').textContent='Abfrage abgebrochen. Gespeicherte Befunde bleiben unverändert.';
}
function validCapabilityGraph(g, name){
 const str=(v,max=200)=>typeof v==='string'&&v.length>0&&v.length<=max&&!/[\x00-\x1f\x7f]/.test(v);
 const list=(a,length=150)=>Array.isArray(a)&&a.length<=length&&a.every(v=>str(v));
 const count=(n,max=12000)=>Number.isSafeInteger(n)&&n>=0&&n<=max;
 const r=g?.repo,h=r?.hygiene,o=g?.configOmissions;
 const knownOmissions=o===undefined||(o!==null&&typeof o==='object'&&!Array.isArray(o)
  &&['scanLimit','size','encoding'].every(k=>Object.hasOwn(o,k)&&count(o[k]))
  &&o.scanLimit+o.size+o.encoding===g.configsSkipped);

 return g?.schemaVersion==='1.0.0'&&str(g.parserVersion,20)&&['valid','partial'].includes(g.status)
  &&knownOmissions&&typeof g.cacheHit==='boolean'&&count(g.configsRead,12)&&count(g.configsSkipped)&&(g.status==='partial')===(g.configsSkipped>0)
  &&list(g.configSignals,64)&&str(r?.id)&&r.id.toLowerCase()===name.toLowerCase()
  &&typeof r.revision==='string'&&/^[a-f0-9]{40}$/.test(r.revision)
  &&list(r.stack)&&list(r.capabilities)&&list(r.entrypoints)&&Array.isArray(r.dependencyEvidence)&&r.dependencyEvidence.length<=150
  &&r.dependencyEvidence.every(e=>e?.path==='package.json'&&str(e.dependency)&&str(e.category))
  &&['green','warn','fail'].includes(h?.status)&&count(h.sensitiveFiles)&&count(h.buildArtifacts)
  &&['hasReadme','hasGitignore','hasEnvExample','hasCiWorkflow'].every(k=>typeof h[k]==='boolean')
  &&Array.isArray(h.leakedEnvFiles)&&h.leakedEnvFiles.length<=2&&h.leakedEnvFiles.every(v=>['.env','.env.*'].includes(v));
}
function capabilityText(id){return Object.hasOwn(capabilityLabel,id)?capabilityLabel[id]:id}
function capabilityNode(tag,msg,cls=''){
 const e=document.createElement(tag);e.className=cls;e.textContent=msg;return e;
}
function capabilityCard(row){
 const card=capabilityNode('article','','repo capabilityCard');
 const status=capabilityState[row.state],graph=row.graph,r=graph?.repo;
 card.append(capabilityNode('h4',row.name),capabilityNode('p',status,'capabilityBadge'));
 if(row.error)card.append(capabilityNode('p',row.error));
 if(!r)return card;
 const h=r.hygiene;
 card.append(capabilityNode('p','Commit '+r.revision,'capabilityCommit'),
  capabilityNode('p','Stack: '+(r.stack.join(' · ')||'Kein bekannter Stack')),
  capabilityNode('p','Hygiene: '+capabilityHygiene[h.status]));
 const signals=[...new Set([...r.capabilities,...graph.configSignals])];
 const details=capabilityNode('details','');
 details.append(capabilityNode('summary','Belege und Dateisignale ('+signals.length+')'),
  capabilityNode('p',graph.configsRead+' Konfigurationen gelesen · '+graph.configsSkipped+' ausgelassen'
    +(graph.cacheHit?' · Befund aus Revisionscache':'')),
  capabilityNode('p','README '+(h.hasReadme?'vorhanden':'fehlt')+' · .gitignore '+(h.hasGitignore?'vorhanden':'fehlt')
   +' · Workflow-Datei '+(h.hasCiWorkflow?'vorhanden':'fehlt')+' · '+h.sensitiveFiles+' sensible Dateimuster · '+h.buildArtifacts+' Build-Artefakte'));
 if(r.entrypoints.length)details.append(capabilityNode('p','Einstiege: '+r.entrypoints.join(' · ')));
 if(!signals.length)details.append(capabilityNode('p','In diesem Scan wurden keine bekannten Signale gefunden.'));
 else{
  const ul=capabilityNode('ul','');
  for(const signal of signals)ul.append(capabilityNode('li',capabilityText(signal)));
  details.append(ul);
 }
 if(r.dependencyEvidence.length){
  const list=capabilityNode('ul','');
  for(const e of r.dependencyEvidence)list.append(capabilityNode('li',e.dependency+' · '+capabilityText(e.category)+' · '+e.path));
  details.append(list);
 }
 if(row.state!=='stale'){
  const observed=new Set(r.dependencyEvidence.map(e=>e.category));
  for(const option of $('matchNeed').options){
   if(!observed.has(option.value))continue;
   const action=capabilityNode('button','Match prüfen: '+option.textContent);action.type='button';
   action.onclick=()=>openCandidateDraft(row.name,option.value);
   details.append(action);
  }
 }
 card.append(details);return card;
}
function capabilityEvidenceKeys(graph){
 const r=graph.repo,pairs=new Map();
 const add=(group,key,label)=>pairs.set(JSON.stringify([group,key]),group+' · '+label);
 for(const item of r.stack)add('Stack',item,item);
 for(const item of r.capabilities)add('Fähigkeit',item,capabilityText(item));
 for(const item of graph.configSignals)add('Konfiguration',item,capabilityText(item));
 for(const e of r.dependencyEvidence)add('Abhängigkeit',[e.dependency,e.category],e.dependency+' ('+capabilityText(e.category)+')');
 return pairs;
}
function capabilityOmissionText(g){
 if(!g.configsSkipped)return 'Keine für den Scan ausgewählte Konfiguration ausgelassen.';
 const o=g.configOmissions;
 if(!o)return 'Gründe für ausgelassene Konfigurationen nicht verfügbar.';
 return 'Ausgelassen: '+[[o.scanLimit,'Scan-Limit'],[o.size,'Dateigröße'],[o.encoding,'kein UTF-8']]
  .filter(([count])=>count>0).map(([count,label])=>count+' × '+label).join(' · ')+'.';
}
function capabilityComparisonGroup(title, entries, counterpart){
 const group=capabilityNode('section','','repo capabilityCompareGroup');
 group.append(capabilityNode('h5',title+' ('+entries.length+')'));
 if(entries.length&&counterpart?.state==='partial')
  group.append(capabilityNode('p','Bei '+counterpart.name+' wegen unvollständiger Prüfung nicht sicher auszuschließen.'));
 if(!entries.length){
  group.append(capabilityNode('p','Keine Hinweise in dieser Gruppe.'));
  return group;
 }
 const list=capabilityNode('ul','');
 for(const line of entries.sort((a,b)=>a.localeCompare(b,'de')))list.append(capabilityNode('li',line));
 group.append(list);
 return group;
}
function renderCapabilityComparison(){
 const results=$('capCompareResults'),status=$('capCompareStatus');
 $('capCompareExport').disabled=true;
 $('capCompareExportStatus').textContent='';
 const eligible=[...capabilityRows.entries()].filter(([,row])=>row.graph&&['valid','partial'].includes(row.state))
  .sort((a,b)=>a[1].name.localeCompare(b[1].name,'de'));
 const lookup=new Map(eligible);
 let removed=false;
 for(const id of ['capCompareA','capCompareB']){
  const s=$(id),prior=s.value;
  s.replaceChildren(new Option('Projekt wählen',''));
  for(const [key,row] of eligible)s.add(new Option(row.name,key));
  if(lookup.has(prior))s.value=prior;
  else if(prior)removed=true;
  s.disabled=eligible.length<2;
 }
 results.replaceChildren();
 const a=$('capCompareA').value,b=$('capCompareB').value;
 if(removed){status.textContent='Ein gewählter Befund ist nicht mehr aktuell und wurde abgewählt.';return}
 if(eligible.length<2){status.textContent='Lade mindestens zwei aktuelle Capability-Befunde.';return}
 if(!a||!b){status.textContent='Wähle zwei Projekte. Die Listenfilter ändern deine Auswahl nicht.';return}
 if(a===b){status.textContent='Wähle zwei verschiedene Projekte.';return}
 const left=lookup.get(a),right=lookup.get(b);
 if(left.graph.parserVersion!==right.graph.parserVersion){
  status.textContent='Unterschiedliche Prüfregeln: Analysiere beide Projekte erneut, bevor du sie vergleichst.';
  return;
 }
 const onLeft=capabilityEvidenceKeys(left.graph),onRight=capabilityEvidenceKeys(right.graph);
 const shared=[],leftOnly=[],rightOnly=[];
 for(const entry of onLeft)(onRight.has(entry[0])?shared:leftOnly).push(entry);
 for(const entry of onRight)if(!onLeft.has(entry[0]))rightOnly.push(entry);
 for(const record of [left,right]){
  const g=record.graph,info=capabilityNode('p','');
  info.append(capabilityNode('strong',record.name),document.createTextNode(' · Commit '),
   capabilityNode('code',g.repo.revision,'capabilityCommit'),
   document.createTextNode(' · '+g.configsRead+' gelesen, '+g.configsSkipped+' ausgelassen'));
  results.append(info,capabilityNode('p',capabilityOmissionText(g),'small'));
 }
 const labels=entries=>entries.map(([,label])=>label);
 results.append(capabilityComparisonGroup('Beidseitig beobachtet',labels(shared)),
  capabilityComparisonGroup('Nur bei '+left.name+' beobachtet',labels(leftOnly),right),
  capabilityComparisonGroup('Nur bei '+right.name+' beobachtet',labels(rightOnly),left));
 status.textContent=(left.state==='partial'||right.state==='partial'?'Mindestens ein Befund ist unvollständig. ':'')
  +'Nicht beobachtet heißt nicht, dass die Fähigkeit fehlt. Der Vergleich prüft keine Kompatibilität.';
 const exportable=/^[0-9A-Za-z-]{1,39}\/[0-9A-Za-z_.-]{1,100}$/;
 if(![left,right].every(row=>exportable.test(row.name))||!/^\d+(?:\.\d+)*$/.test(left.graph.parserVersion)){
  $('capCompareExportStatus').textContent='Download nicht möglich: Projektkennung oder Prüfversion hat ein unbekanntes Format.';
  return;
 }
 $('capCompareExport').disabled=false;
 return {left,right,shared,leftOnly,rightOnly};
}
const capabilityExportStacks=new Set(['Go','Python','Rust','Flutter','Gradle Kotlin DSL','Gradle','JavaScript','TypeScript','React Native','Expo']);
const capabilityExportPackages=new Set(['@modelcontextprotocol/sdk','bullmq','ioredis','@opentelemetry/api','expo-av','expo-audio',
 'react-native-midi','@trpc/server','stripe','openrouter','@openrouter/sdk','ollama','pg','postgres','readable-stream']);
function capabilityExportGroup(entries){
 const items=[];
 for(const [key] of [...entries].sort(([a],[b])=>a<b?-1:a>b?1:0)){
  const [kind,value]=JSON.parse(key);
  if(kind==='Stack'&&capabilityExportStacks.has(value))items.push({type:'stack',id:value});
  if((kind==='Fähigkeit'||kind==='Konfiguration')&&Object.hasOwn(capabilityLabel,value))
   items.push({type:kind==='Fähigkeit'?'capability':'configuration',id:value});
  if(kind==='Abhängigkeit'&&capabilityExportPackages.has(value[0])&&Object.hasOwn(capabilityLabel,value[1]))
   items.push({type:'dependency',id:value[0],category:value[1]});
 }
 return {items,omitted:entries.length-items.length};
}
function exportCapabilityComparison(){
 if($('projectHub').hidden||$('capabilityPanel').hidden||!$('capCompare').open)return;
 const pair=renderCapabilityComparison();
 if(!pair)return;
 const {left,right,shared,leftOnly,rightOnly}=pair;
 const project=({name,state,graph:g})=>({repository:name,revision:g.repo.revision,coverage:state,
  configsRead:g.configsRead,configsSkipped:g.configsSkipped,
  configOmissions:g.configOmissions?{scanLimit:g.configOmissions.scanLimit,size:g.configOmissions.size,encoding:g.configOmissions.encoding}:null});
 const report={schemaVersion:'1.1.0',kind:'nexusforge-capability-comparison',parserVersion:left.graph.parserVersion,
  left:project(left),right:project(right),shared:capabilityExportGroup(shared),
  leftOnly:capabilityExportGroup(leftOnly),rightOnly:capabilityExportGroup(rightOnly),
  limitation:'Nicht beobachtet heißt nicht, dass die Fähigkeit fehlt. Die Befunde prüfen keine Kompatibilität.'};
 let url,link;
 try{
  url=URL.createObjectURL(new Blob([JSON.stringify(report,null,2)+'\n'],{type:'application/json'}));
  link=document.createElement('a');link.href=url;link.download='nexusforge-capability-vergleich.json';
  document.body.append(link);link.click();
  $('capCompareExportStatus').textContent='Download angefordert. Prüfe die Downloads deines Browsers.';
 }catch{
  $('capCompareExportStatus').textContent='Download konnte nicht gestartet werden.';
 }finally{
  link?.remove();
  if(url)setTimeout(()=>URL.revokeObjectURL(url),1000);
 }
}
function renderCapabilities(){
 renderCapabilityComparison();
 const rows=[...capabilityRows.values()].sort((a,b)=>a.name.localeCompare(b.name,'de'));
 const select=$('capabilityStack'),prior=select.value;
 select.replaceChildren(new Option('Alle Stacks',''));
 for(const name of [...new Set(rows.flatMap(r=>r.graph?.repo.stack||[]))].sort())select.add(new Option(name,name));
 if([...select.options].some(o=>o.value===prior))select.value=prior;
 const stack=select.value,state=$('capabilityState').value,hygiene=$('capabilityHygiene').value,q=$('capabilitySearch').value.toLowerCase().trim();
 const shown=rows.filter(row=>{
  const r=row.graph?.repo;
  return (!state||row.state===state)&&(!hygiene||r?.hygiene.status===hygiene)&&(!stack||r?.stack.includes(stack))
   &&(!q||[row.name,...(r?.stack||[]),...(r?.capabilities||[]),...(row.graph?.configSignals||[])]
    .some(term=>term.toLowerCase().includes(q)||capabilityText(term).toLowerCase().includes(q)));
 });
 $('capabilityCount').textContent=shown.length+' von '+rows.length+' geprüften oder angefragten Projekten angezeigt.';
 $('capabilityResults').replaceChildren(...shown.map(capabilityCard));
 if(!shown.length)$('capabilityResults').append(capabilityNode('p',rows.length?'Keine geladenen Befunde passen zu den Filtern.':'Noch keine Capability-Befunde geladen.'));
}
async function scanCapabilities(repo){
 const name=repo.full_name,key=name.toLowerCase();
 if(capabilityScan?.key===key){$('capabilityHeading').focus();return}
 cancelCapabilityScan(false);
 const controller=new AbortController(), access=accessGeneration;
 const current=()=>capabilityScan?.controller===controller&&accessGeneration===access&&!$('projectHub').hidden;
 capabilityScan={controller,key};
 $('capabilityPanel').hidden=false;$('capabilityHeading').focus();
 $('capabilityStatus').textContent='Prüfe GitHub-Befunde für '+name+' …';
 $('capabilityResults').setAttribute('aria-busy','true');$('capabilityCancel').hidden=false;
 let timedOut=false;
 const deadline=setTimeout(()=>{timedOut=true;controller.abort()},32000);
 const save=row=>{
  if(!capabilityRows.has(key)&&capabilityRows.size>=100)capabilityRows.delete(capabilityRows.keys().next().value);
  capabilityRows.set(key,row);renderCapabilities();
 };
 try{
  const data=await request('/api/ecosystem/scan?format=graph&repository='+encodeURIComponent(name),undefined,controller.signal);
  if(!current())return;
  if(!validCapabilityGraph(data,name))throw Error('Ungültiger Capability-Befund.');
  save({name,graph:data,state:data.status});
  $('capabilityStatus').textContent=data.status==='partial'?'Befund geladen; einige Konfigurationen wurden ausgelassen.':'Befund geladen.';
 }catch(e){
  if(!current())return;
  if(e.status===401||e.status===403){
   clearProjectAccess();$('token').focus();return;
  }
  const msg=e.status===429?'GitHub-Kontingent erreicht. Später erneut versuchen.'
   :e.status===422?'Root-Manifest ist ungültig oder zu groß.'
   :e.status===404?'Repository nicht mehr im sichtbaren Inventar.'
   :timedOut||e.status===504?'Zeitlimit der Capability-Abfrage erreicht.'
   :e.message==='Ungültiger Capability-Befund.'?e.message:'Capability-Abfrage fehlgeschlagen.';
  const existing=capabilityRows.get(key)?.graph;
  // A 404 is a visibility change, not a transient failure: discard its evidence.
  const graph=e.status===404?null:existing;
  save({name,graph,state:graph?'stale':'unavailable',error:msg});
  $('capabilityStatus').textContent=msg+(graph?' Vorheriger Stand bleibt sichtbar, ohne Match-Aktion.':'');
 }finally{
  clearTimeout(deadline);
  if(current()){capabilityScan=null;$('capabilityResults').removeAttribute('aria-busy');$('capabilityCancel').hidden=true}
 }
}
for(const id of ['capabilitySearch','capabilityState','capabilityHygiene','capabilityStack']){
 $(id).addEventListener(id==='capabilitySearch'?'input':'change',renderCapabilities);
}
for(const id of ['capCompareA','capCompareB'])$(id).addEventListener('change',renderCapabilityComparison);
$('capCompareExport').addEventListener('click',exportCapabilityComparison);
$('capabilityCancel').onclick=()=>{cancelCapabilityScan(true);$('capabilityHeading').focus()};

function openCandidateDraft(repository,category){
 const source=repositories.find(r=>r.full_name.toLowerCase()===repository.toLowerCase());
 if(!source)return;
 selectTab('match');clearMatchResults(true);
 $('matchSource').value=source.full_name;
 if($('matchTarget').value===source.full_name)$('matchTarget').value='';
 $('matchNeed').value=category;
 $('matchStatus').textContent='Quelle und Bedarf übernommen. Ziel wählen und Analyse starten.';
 $('matchTarget').focus();
}
let selectedRepo=null, networkZoom=1, networkListMode=false, networkPage=0;
const networkPageSize=50;
const palette=['#38bdf8','#a855f7','#2dd4bf','#fbbf24','#ec4899','#818cf8','#34d399','#94a3b8'];
const language=r=>r.language||'Unbekannt';
function refreshNetworkLanguages(){
 const select=$('networkLanguage'),previous=select.value;
 select.replaceChildren(new Option('Alle',''));
 for(const name of [...new Set(repositories.map(language))].sort())select.add(new Option(name,name));
 if([...select.options].some(o=>o.value===previous))select.value=previous;
}
function svgEl(tag,attrs){const el=document.createElementNS('http://www.w3.org/2000/svg',tag);for(const [k,v] of Object.entries(attrs))el.setAttribute(k,String(v));return el}
function focusRepo(r,control){selectedRepo=r;renderNetwork(document.activeElement===control?control:null)}
function renderNetwork(previousControl=null){
 const svg=$('networkCanvas'),list=$('networkList'),filter=$('networkLanguage').value;
 svg.replaceChildren();list.replaceChildren();svg.hidden=networkListMode;list.hidden=!networkListMode;
 const query=$('networkSearch').value.trim().toLowerCase();
 const all=repositories.filter(r=>(!filter||language(r)===filter)
  &&(!query||[r.full_name,r.default_branch].some(v=>String(v||'').toLowerCase().includes(query))));
 const visible=all.slice(0,200);
 const lastPage=Math.max(0,Math.ceil(all.length/networkPageSize)-1);
 networkPage=Math.min(networkPage,lastPage);
 const offset=networkPage*networkPageSize;
 const pageItems=all.slice(offset,offset+networkPageSize);
 $('networkPages').hidden=!networkListMode||lastPage===0;
 $('networkPrevious').disabled=networkPage===0;
 $('networkNext').disabled=networkPage===lastPage;
 if(selectedRepo&&!all.some(r=>r.id===selectedRepo.id))selectedRepo=null;
 $('networkStatus').textContent=!all.length?(repositories.length?'Keine Projekte entsprechen der Suche oder dem Sprachfilter.':'Noch keine Projekte geladen.')
  :networkListMode?'Projekte '+(offset+1)+'–'+(offset+pageItems.length)+' von '+all.length
  :visible.length+' von '+all.length+' Projekten im Diagramm'+(visible.length<all.length?' · Alle Treffer in der Liste':'');
 $('networkDetail').hidden=!selectedRepo;
 if(selectedRepo){$('networkName').textContent=selectedRepo.full_name;$('networkMeta').textContent=language(selectedRepo)+' · '+selectedRepo.default_branch}
 const groups=[...new Set(visible.map(language))].sort();
 const scene=svgEl('g',{});
 const n=groups.length,columns=Math.max(1,Math.ceil(Math.sqrt(n))),rows=Math.max(1,Math.ceil(n/columns)),cellW=640/columns,cellH=480/rows;
 let focusX=320,focusY=240,replacement=null;
 const restoreSelectionFocus=previousControl!==null;
 groups.forEach((lang,i)=>{
  const cx=(i%columns+.5)*cellW,cy=(Math.floor(i/columns)+.5)*cellH,color=palette[i%palette.length],members=visible.filter(r=>language(r)===lang);
  const orbit=Math.max(12,Math.min(cellW,cellH)*.34);
  scene.append(svgEl('ellipse',{cx,cy,rx:orbit,ry:orbit*.7,fill:color,'fill-opacity':'.05',stroke:color,'stroke-opacity':'.3'}));
  const label=svgEl('text',{x:cx,y:cy,'text-anchor':'middle'});label.textContent=lang+' · '+members.length;scene.append(label);
  members.forEach((r,j)=>{
   const a=2*Math.PI*j/members.length,radial=members.length>12?orbit*(.5+.5*(j%3)/2):orbit,x=cx+Math.cos(a)*radial,y=cy+Math.sin(a)*radial*.7;
   const active=selectedRepo&&selectedRepo.id===r.id;
   if(active){focusX=x;focusY=y}
   const node=svgEl('g',{role:'button',tabindex:'0','aria-label':r.full_name,'aria-pressed':String(Boolean(active)),opacity:selectedRepo&&!active?'.4':'1'});
   const title=svgEl('title',{});title.textContent=r.full_name;node.append(title,svgEl('circle',{cx:x,cy:y,r:active?9:5,fill:color,stroke:active?'#fff':color,'stroke-width':active?2:1}));
   node.addEventListener('click',()=>focusRepo(r,node));node.addEventListener('keydown',e=>{if(e.key==='Enter'||e.key===' '){e.preventDefault();focusRepo(r,node)}});scene.append(node);
   if(active&&restoreSelectionFocus&&!networkListMode)replacement=node;
  });
 });
 svg.setAttribute('viewBox',[Math.max(0,Math.min(640-640/networkZoom,focusX-320/networkZoom)),Math.max(0,Math.min(480-480/networkZoom,focusY-240/networkZoom)),640/networkZoom,480/networkZoom].join(' '));svg.append(scene);
 if(networkListMode)for(const r of pageItems){
  const active=selectedRepo&&selectedRepo.id===r.id;
  const button=document.createElement('button');button.textContent=r.full_name;button.setAttribute('aria-pressed',String(Boolean(active)));button.onclick=()=>focusRepo(r,button);list.append(button);
  if(active&&restoreSelectionFocus)replacement=button;
 }
 replacement?.focus({preventScroll:true});
}
function changeNetworkPage(delta){
 networkPage=Math.max(0,networkPage+delta);renderNetwork();
 $('networkList').querySelector('button')?.focus();
}
$('networkPrevious').onclick=()=>changeNetworkPage(-1);
$('networkNext').onclick=()=>changeNetworkPage(1);
$('networkLanguage').onchange=()=>{networkPage=0;selectedRepo=null;renderNetwork()};
$('networkSearch').oninput=()=>{networkPage=0;renderNetwork()};
$('zoomIn').onclick=()=>{networkZoom=Math.min(4,networkZoom*1.25);renderNetwork()};
$('zoomOut').onclick=()=>{networkZoom=Math.max(1,networkZoom/1.25);renderNetwork()};
$('resetNetwork').onclick=()=>{networkZoom=1;networkPage=0;selectedRepo=null;$('networkLanguage').value='';$('networkSearch').value='';renderNetwork()};
$('networkListToggle').onclick=()=>{networkListMode=!networkListMode;$('networkListToggle').setAttribute('aria-pressed',String(networkListMode));renderNetwork()};
$('networkInspect').onclick=()=>{if(selectedRepo){selectTab('hub');scanRepo(selectedRepo)}};
refreshNetworkLanguages();renderNetwork();

let matchGeneration=0, matchRequest=null, promptPreviewRevision=0, promptCopyAttempt=0;
function clearMatchResults(keepSaved=false){
 matchGeneration++;matchRequest?.abort();matchRequest=null;$('findMatches').disabled=false;
 $('matchResults').setAttribute('aria-busy','false');$('matchResults').replaceChildren();$('matchStatus').textContent='Noch keine aktuelle Analyse.';
 if(keepSaved&&roadmapExportSnapshot)return;
 roadmapExportSnapshot=null;renderRoadmapExportFreshness();
 promptPreviewRevision++;$('exportOrigin').textContent='';$('exportPrompt').value='';$('copyPrompt').disabled=true;$('handoffChat').disabled=true;$('exportStatus').textContent='';
}
function cancelCandidateOnLeave(){
 if(!matchRequest)return;
 clearMatchResults(true);
 $('matchStatus').textContent='Kandidatenanalyse beim Tabwechsel abgebrochen. Erneut starten.';
}
function refreshMatchProjects(){
 for(const id of ['matchSource','matchTarget']){
  const el=$(id),prev=el.value;
  el.replaceChildren(new Option('Projekt auswählen',''));
  for(const r of repositories)el.add(new Option(r.full_name,r.full_name));
  if([...el.options].some(o=>o.value===prev))el.value=prev;
 }
}
$('matchTab').onclick=()=>selectTab('match');
for(const id of ['matchSource','matchTarget','matchNeed'])$(id).onchange=()=>clearMatchResults(true);
function validCandidateResponse(d,source,target,need){
 const nonempty=v=>typeof v==='string'&&v.trim().length>0;
 const sameRepo=(a,b)=>nonempty(a)&&a.toLowerCase()===b.toLowerCase();
 if(typeof d?.manifest_found!=='boolean'||typeof d.revision!=='string'||!/^[a-f0-9]{40}$/.test(d.revision)
    ||!Array.isArray(d.candidates)||d.candidates.length>1)return false;
 return d.candidates.every(item=>d.manifest_found&&sameRepo(item?.source,source)&&sameRepo(item?.target,target)
    &&item.category===need&&item.revision===d.revision&&item.status==='investigation-required'&&nonempty(item.prompt)
    &&Array.isArray(item.steps)&&item.steps.length>0&&item.steps.every(nonempty)
    &&Array.isArray(item.evidence)&&item.evidence.length>0
    &&item.evidence.every(e=>e?.path==='package.json'&&e.category===need&&nonempty(e.dependency)));
}
$('findMatches').onclick=async()=>{
 clearMatchResults(true);
 const source=$('matchSource').value,target=$('matchTarget').value,need=$('matchNeed').value;
 if(!source||!target||source===target){$('matchStatus').textContent='Wähle zwei unterschiedliche Projekte.';return}
 const gen=matchGeneration,btn=$('findMatches'),controller=new AbortController();
 matchRequest=controller;btn.disabled=true;$('matchResults').setAttribute('aria-busy','true');$('matchStatus').textContent='Prüfe Manifest und Quellrevision …';
 let timedOut=false;
 const deadline=setTimeout(()=>{timedOut=true;controller.abort()},10000);
 try{
  const d=await request('/api/ecosystem/candidates?'+new URLSearchParams({source,target,need}).toString(),undefined,controller.signal);
  if(gen!==matchGeneration)return;
  if(!validCandidateResponse(d,source,target,need))throw Error('Ungültige Kandidatenantwort');
  $('matchStatus').textContent=d.candidates.length?'1 Untersuchungskandidat · Manifest gefunden'
    :d.manifest_found?'Manifest gefunden, aber kein Hinweis für diesen Bedarf.':'Manifest nicht verfügbar.';
  for(const item of d.candidates){
   const card=document.createElement('article');card.className='repo';
   const title=document.createElement('strong');title.textContent=item.source+' → '+item.target;
   const meta=document.createElement('p');meta.textContent=item.category+' · Prüfung erforderlich · '+item.revision;
   const evidence=document.createElement('p');evidence.textContent=item.evidence.map(e=>e.dependency+' ('+e.path+')').join(', ');
   const steps=document.createElement('ol');for(const s of item.steps){const li=document.createElement('li');li.textContent=s;steps.append(li)}
   const b=document.createElement('button');b.textContent='Prompt übernehmen';b.onclick=()=>{roadmapExportSnapshot=null;renderRoadmapExportFreshness();promptPreviewRevision++;$('exportPrompt').value=item.prompt;$('copyPrompt').disabled=false;$('handoffChat').disabled=false;$('exportOrigin').textContent='Untersuchungsvorschlag: '+item.source+' → '+item.target+'. Nicht gespeichert.';$('exportStatus').textContent='Noch nicht an den Chat übergeben.';$('exportPrompt').focus()};
   const save=document.createElement('button');save.textContent='In Roadmap übernehmen';
   save.onclick=()=>saveRoadmap({source:item.source,target:item.target,need:item.category,revision:item.revision},save);
   card.append(title,meta,evidence,steps,b,save);$('matchResults').append(card)
  }
 }catch(e){
  if(gen!==matchGeneration)return;
  if(timedOut)$('matchStatus').textContent='Zeitlimit der Kandidatenanalyse erreicht. Erneut versuchen.';
  else if(e.status===401||e.status===403){
   const restoreFocus=document.activeElement===btn||document.activeElement===document.body;
   clearRoadmapAccess();
   $('matchStatus').textContent='Zugriff verweigert. Prüfe den Server-Zugriffstoken.';
   $('roadmapStatus').textContent='Zugriff verweigert. Lade die Aufgaben nach erneuter Anmeldung.';
   if(restoreFocus)$('token').focus();
  }else if(e.message==='Ungültige Kandidatenantwort')$('matchStatus').textContent=e.message;
  else $('matchStatus').textContent='Kandidatenanalyse derzeit nicht verfügbar. Erneut versuchen.';
 }finally{clearTimeout(deadline);if(gen===matchGeneration){btn.disabled=false;matchRequest=null;$('matchResults').setAttribute('aria-busy','false')}}
};
$('copyPrompt').onclick=async()=>{
 const preview=$('exportPrompt'),button=$('copyPrompt'),value=preview.value;
 if(button.disabled||!value)return;
 const revision=promptPreviewRevision, attempt=++promptCopyAttempt;
 const current=()=>revision===promptPreviewRevision&&attempt===promptCopyAttempt&&!$('matchPanel').hidden;
 try{
  await navigator.clipboard.writeText(value);
  if(current())$('exportStatus').textContent='Kopiert.';
 }catch(e){
  if(!current())return;
  if(document.activeElement===button){preview.focus();preview.select();
   $('exportStatus').textContent='Automatisches Kopieren nicht verfügbar. Markierten Text manuell kopieren.';
  }else $('exportStatus').textContent='Automatisches Kopieren nicht verfügbar. Markiere den Prompt zum manuellen Kopieren.';
 }
};
$('handoffChat').onclick=()=>{if(!$('exportPrompt').value)return;if($('prompt').value.trim()&&!window.confirm('Vorhandenen Chatentwurf ersetzen?'))return;$('prompt').value=$('exportPrompt').value;selectTab('chat');$('prompt').focus()};

let roadmapGeneration=0, accessGeneration=0, roadmapTasks=null, roadmapPage=0;
const roadmapPageSize=20;
let roadmapReceiptRequest=null;
function resetRoadmapReceipt(){
 const previous=roadmapReceiptRequest;roadmapReceiptRequest=null;
 if(previous){previous.controller.abort();previous.button.disabled=false;
  if(previous.status.isConnected)previous.status.textContent='Prüfung abgebrochen. Kein Beleg.'}
}
function downloadRoadmapReceipt(task){
 const b=task.blueprint;
 const bundle={schema:'nexusforge-roadmap-receipt/v1',id:task.id,status:task.status,created_at:task.created_at,
  source:b.source,target:b.target,category:b.category,revision:b.revision,evidence:'stored-task-only'};
 const url=URL.createObjectURL(new Blob([JSON.stringify(bundle,null,2)+'\n'],{type:'application/json'}));
 const a=document.createElement('a');a.href=url;a.download='nexusforge-beleg-'+task.id.slice(0,12)+'.json';
 document.body.append(a);a.click();a.remove();setTimeout(()=>URL.revokeObjectURL(url),1000);
}
function sameRoadmapContent(expected,stored){
 const a=expected.blueprint,b=stored.blueprint,steps=a.steps??[],otherSteps=b.steps??[];
 return a.prompt===b.prompt&&steps.length===otherSteps.length&&steps.every((step,i)=>step===otherSteps[i])&&
  a.evidence.length===b.evidence.length&&a.evidence.every((e,i)=>{
   const other=b.evidence[i];
   return e.path===other.path&&e.dependency===other.dependency&&e.category===other.category;
  });
}
async function verifyRoadmapReceipt(task,button,status,exportButton){
 if(button.disabled)return;
 resetRoadmapReceipt();
 const controller=new AbortController(), accessGen=accessGeneration;
 const active={controller,button,status};
 roadmapReceiptRequest=active;button.disabled=true;
 const current=()=>accessGen===accessGeneration&&roadmapReceiptRequest===active&&status.isConnected;
 exportButton.hidden=true;exportButton.onclick=null;
 status.textContent='Prüfe einzelnen Beleg …';
 let timedOut=false;
 const deadline=setTimeout(()=>{timedOut=true;controller.abort()},10000);
 try{
  const result=await request('/api/ecosystem/roadmap/'+encodeURIComponent(task.id),undefined,controller.signal);
  if(!current())return;
  if(!validRoadmapResponse({tasks:[result]})||result.id!==task.id||
    result.blueprint.source!==task.blueprint.source||result.blueprint.target!==task.blueprint.target||
    result.blueprint.category!==task.blueprint.category||result.blueprint.revision!==task.blueprint.revision)
   throw Error('Ungültiger Beleg');
  if(result.created_at!==task.created_at||!sameRoadmapContent(task,result)){
   markRoadmapTaskOutdated(task.id);
   status.textContent='Der Speicherstand hat sich geändert. Aufgaben erneut laden.';
   return;
  }
  status.textContent='Speicherung bestätigt · '+result.id.slice(0,12)+'. Keine Ausführung oder Live-Abnahme bestätigt.';
  exportButton.onclick=()=>{if(accessGen===accessGeneration&&exportButton.isConnected)downloadRoadmapReceipt(result)};
  exportButton.hidden=false;
 }catch(e){
  if(!current())return;
  if(timedOut)status.textContent='Zeitlimit der Speicherprüfung erreicht. Kein Beleg.';
  else if(e.status===401||e.status===403){
   const restoreFocus=document.activeElement===button||document.activeElement===document.body;
   clearRoadmapAccess();
   $('roadmapStatus').textContent='Zugriff verweigert. Prüfe den Server-Zugriffstoken.';
   if(restoreFocus)$('token').focus();
  }
  else if(e.status===404){
   markRoadmapTaskOutdated(task.id);
   status.textContent='Auftrag nicht mehr im Speicher gefunden.';
  }
  else if(e.status===503)status.textContent='Speicherprüfung derzeit nicht verfügbar. Kein Beleg.';
  else status.textContent='Beleg konnte nicht verifiziert werden.';
 }finally{
  clearTimeout(deadline);
  if(current()){roadmapReceiptRequest=null;button.disabled=false}
 }
}

let roadmapSaveRequest=null, pendingRoadmapSave=null;
function resetRoadmapSave(){
 roadmapSaveRequest?.abort();roadmapSaveRequest=null;pendingRoadmapSave=null;
 $('roadmapRetry').hidden=true;$('roadmapRetry').disabled=false;
}
async function saveRoadmap(payload,button){
 if(roadmapSaveRequest||button.disabled)return;
 const controller=new AbortController(), accessGen=accessGeneration, feedback=$('roadmapSaveStatus'), retry=$('roadmapRetry');
 const current=()=>controller===roadmapSaveRequest&&accessGen===accessGeneration;
 roadmapSaveRequest=controller;pendingRoadmapSave=null;
 if(button!==retry)retry.hidden=true;
 button.disabled=true;feedback.textContent='Speichere Auftrag …';
 try{
  const task=await request('/api/ecosystem/roadmap',payload,controller.signal);
  if(!current())return;
  if(!validRoadmapResponse({tasks:[task]})||task.blueprint.source.toLowerCase()!==payload.source.toLowerCase()
    ||task.blueprint.target.toLowerCase()!==payload.target.toLowerCase()||task.blueprint.category!==payload.need
    ||task.blueprint.revision!==payload.revision)throw Error('Ungültige Aufgabenantwort');
  retry.hidden=true;
  feedback.textContent='Auftrag gespeichert: '+task.id.slice(0,12)+'.';
  if(!$('matchPanel').hidden)await loadRoadmap();
  else $('roadmapStatus').textContent='Auftrag gespeichert. Aufgaben neu laden.';
 }catch(e){
  if(!current())return;
  retry.hidden=true;
  if(e.status===401||e.status===403){clearRoadmapAccess();feedback.textContent='Speichern abgewiesen. Prüfe den Server-Zugriffstoken.'}
  else if(e.code==='roadmap_capacity')feedback.textContent='Roadmap voll. Der neue Auftrag wurde nicht angenommen.';
  else if(e.status===409)feedback.textContent='Kandidat nicht mehr aktuell. Analyse erneut starten.';
  else if(!e.status||e.status>=500){
   pendingRoadmapSave=Object.freeze({...payload});retry.hidden=false;
   feedback.textContent='Speicherung nicht bestätigt: '+payload.source+' → '+payload.target+' · '+payload.need+'.';
  }else feedback.textContent='Auftrag abgewiesen. Analyse erneut starten.';
 }finally{
  if(current()){roadmapSaveRequest=null;button.disabled=false}
  else if(button!==retry)button.disabled=false;
 }
}
$('roadmapRetry').onclick=()=>{if(pendingRoadmapSave)saveRoadmap(pendingRoadmapSave,$('roadmapRetry'))};

let roadmapExportSnapshot=null, roadmapListStale=false;
const outdatedRoadmapIDs=new Set();
function markRoadmapTaskOutdated(id){
 outdatedRoadmapIDs.add(id);
 $('roadmapPrompt-'+id)?.setAttribute('aria-disabled','true');
 invalidateRoadmapPrompt(id);
}
function renderRoadmapExportFreshness(){
 const notice=$('exportFreshness');
 const stale=roadmapListStale&&roadmapExportSnapshot!==null;
 notice.hidden=!stale;
 notice.textContent=stale?'Vorschau aus der zuletzt geladenen Liste. Noch nicht erneut bestätigt.':'';
}
function recheckRoadmapPrompt(tasks){
 const selected=roadmapExportSnapshot;
 if(!selected)return;
 const stored=tasks.find(task=>task.id===selected.id);
 if(stored&&stored.created_at===selected.created_at&&stored.blueprint.source===selected.blueprint.source&&
   stored.blueprint.target===selected.blueprint.target&&sameRoadmapContent(selected,stored))return;
 invalidateRoadmapPrompt(selected.id);
}
function invalidateRoadmapPrompt(id){
 if(roadmapExportSnapshot?.id!==id)return;
 roadmapExportSnapshot=null;
 promptPreviewRevision++;$('exportOrigin').textContent='';$('exportPrompt').value='';$('copyPrompt').disabled=true;$('handoffChat').disabled=true;
 $('exportStatus').textContent='Der gespeicherte Auftrag hat sich geändert oder fehlt. Lade die Aufgaben erneut und wähle einen aktuellen Auftrag.';
 renderRoadmapExportFreshness();
}
function openStoredRoadmapPrompt(task){
 if(outdatedRoadmapIDs.has(task.id))return;
 const b=task.blueprint, preview=$('exportPrompt');
 roadmapExportSnapshot=task;
 promptPreviewRevision++;preview.value=b.prompt;$('copyPrompt').disabled=false;$('handoffChat').disabled=false;
 $('exportOrigin').textContent='Gespeicherter Auftrag: '+b.source+' → '+b.target+'.';
 $('exportStatus').textContent='Noch nicht an den Chat übergeben.';
 renderRoadmapExportFreshness();preview.focus();
}
function renderRoadmap(restoreFocus=false){
 const list=$('roadmapList'), previous=document.activeElement;
 const previousID=restoreFocus&&list.contains(previous)?previous.id:'';
 const previousCard=previousID?previous.closest('article')?.getAttribute('aria-labelledby'):'';
 resetRoadmapReceipt();
 const query=$('roadmapSearch').value.trim().toLowerCase();
 const matches=(roadmapTasks||[]).filter(t=>[t.blueprint.source,t.blueprint.target,t.blueprint.category,t.blueprint.revision,t.id]
   .some(v=>typeof v==='string'&&v.toLowerCase().includes(query)));
 const last=Math.max(0,Math.ceil(matches.length/roadmapPageSize)-1);
 roadmapPage=Math.min(roadmapPage,last);
 const offset=roadmapPage*roadmapPageSize, rows=matches.slice(offset,offset+roadmapPageSize);
 const next=document.createDocumentFragment();
 for(const task of rows){const b=task.blueprint,card=document.createElement('article');card.className='repo';const title=document.createElement('strong');title.tabIndex=-1;title.textContent=b.source+' → '+b.target;title.id='roadmapTitle-'+task.id;card.setAttribute('aria-labelledby',title.id);const meta=document.createElement('p');meta.textContent=task.status+' · '+b.category+' · '+new Date(task.created_at).toLocaleString('de-DE');const revision=document.createElement('p');revision.textContent='Quellrevision: '+b.revision;revision.id='roadmapRevision-'+task.id;meta.id='roadmapMeta-'+task.id;card.setAttribute('aria-describedby',meta.id+' '+revision.id);const button=document.createElement('button');button.textContent='Gespeicherten Prompt öffnen';button.id='roadmapPrompt-'+task.id;if(outdatedRoadmapIDs.has(task.id))button.setAttribute('aria-disabled','true');button.setAttribute('aria-describedby',title.id);button.onclick=()=>openStoredRoadmapPrompt(task);const verify=document.createElement('button');verify.textContent='Speicherbeleg prüfen';verify.id='roadmapVerify-'+task.id;const receipt=document.createElement('p');receipt.id='roadmapReceipt-'+task.id;receipt.setAttribute('role','status');verify.setAttribute('aria-describedby',title.id+' '+receipt.id);const download=document.createElement('button');download.textContent='Prüfbeleg als JSON speichern';download.id='roadmapDownload-'+task.id;download.setAttribute('aria-describedby',title.id);download.hidden=true;verify.onclick=()=>verifyRoadmapReceipt(task,verify,receipt,download);card.append(title,meta,revision,button,verify,receipt,download);next.append(card)}
 list.replaceChildren(next);
 if(previousID){
  const replacement=$(previousID);
  const target=replacement&&!replacement.hidden&&!replacement.disabled?replacement:$(previousCard)||$('roadmapSearch');
  target.focus({preventScroll:true});
 }
 $('roadmapPages').hidden=last===0;
 $('roadmapPrevious').disabled=roadmapPage===0;$('roadmapNext').disabled=roadmapPage===last;
 $('roadmapPageStatus').textContent=matches.length?'Aufgaben '+(offset+1)+'–'+(offset+rows.length)+' von '+matches.length
  :roadmapTasks?.length?'Keine Aufgaben entsprechen der Suche.':'';
}
function resetRoadmapList(){
 outdatedRoadmapIDs.clear();roadmapTasks=null;roadmapPage=0;$('roadmapSearch').value='';renderRoadmap();
}
$('roadmapSearch').oninput=()=>{roadmapPage=0;renderRoadmap()};
function changeRoadmapPage(delta){
 roadmapPage=Math.max(0,roadmapPage+delta);renderRoadmap();
 $('roadmapList').querySelector('strong')?.focus();
}
$('roadmapPrevious').onclick=()=>changeRoadmapPage(-1);
$('roadmapNext').onclick=()=>changeRoadmapPage(1);
function clearRoadmapAccess(){
 roadmapExportSnapshot=null;roadmapListStale=false;$('exportFreshness').hidden=true;$('exportFreshness').textContent='';cancelRoadmapLoad();resetRoadmapSave();resetRoadmapList();promptPreviewRevision++;$('exportOrigin').textContent='';$('exportPrompt').value='';$('copyPrompt').disabled=true;$('handoffChat').disabled=true;$('exportStatus').textContent='';$('roadmapSaveStatus').textContent='';
}
function validRoadmapTimestamp(value){
 if(typeof value!=='string')return false;
 const match=/^(\d{4})-(\d{2})-(\d{2})T(?:[01]\d|2[0-3]):[0-5]\d:[0-5]\d(?:\.\d{1,9})?(?:Z|[+-](?:[01]\d|2[0-3]):[0-5]\d)$/.exec(value);
 if(!match||!Number.isFinite(Date.parse(value)))return false;
 const y=Number(match[1]),m=Number(match[2]),d=Number(match[3]);
 const feb=y%4===0&&(y%100!==0||y%400===0)?29:28;
 const end=[31,feb,31,30,31,30,31,31,30,31,30,31][m-1];
 return y>0&&d>=1&&d<=end;
}
function validRoadmapResponse(data){
 if(!Array.isArray(data?.tasks)||data.tasks.length>1000)return false;
 const seen=new Set(), text=v=>typeof v==='string'&&v.trim().length>0;
 const repo=v=>text(v)&&/^[A-Za-z0-9_.-]+\/[A-Za-z0-9_.-]+$/.test(v)&&v.split('/').every(p=>p!=='.'&&p!=='..');
 for(const t of data.tasks){
  const b=t?.blueprint;
  if(typeof t?.id!=='string'||!/^[a-f0-9]{64}$/.test(t.id)||seen.has(t.id)||t.status!=='planned'
    ||!validRoadmapTimestamp(t.created_at)
    ||!repo(b?.source)||!repo(b.target)||b.source.toLowerCase()===b.target.toLowerCase()
    ||!text(b.category)||/[\r\n]/.test(b.category)||typeof b.revision!=='string'||!/^[a-f0-9]{40}$/.test(b.revision)
    ||b.status!=='investigation-required'||!text(b.prompt)||!Array.isArray(b.evidence)||b.evidence.length===0
    ||!b.evidence.every(e=>text(e?.path)&&text(e.dependency)&&e.category===b.category)
    ||(b.steps!=null&&(!Array.isArray(b.steps)||!b.steps.every(text))))return false;
  seen.add(t.id);
 }
 return true;
}
let roadmapLoadController=null;
function cancelRoadmapLoad(announce=false){
 const active=roadmapLoadController;
 if(!active)return;
 roadmapGeneration++;roadmapLoadController=null;active.abort();
 $('refreshRoadmap').disabled=false;$('roadmapList').removeAttribute('aria-busy');
 if(announce){roadmapListStale=roadmapTasks!==null;renderRoadmapExportFreshness();$('roadmapStatus').textContent=roadmapTasks!==null
  ? 'Abruf abgebrochen. Letzter geladener Stand sichtbar.'
  : 'Abruf abgebrochen. Aufgaben erneut laden.';}
}
async function loadRoadmap(){
 const btn=$('refreshRoadmap'), list=$('roadmapList'), status=$('roadmapStatus');
 if(btn.disabled)return;
 const hadRefreshFocus=document.activeElement===btn;
 const gen=++roadmapGeneration, controller=new AbortController();roadmapLoadController=controller;btn.disabled=true;list.setAttribute('aria-busy','true');status.textContent='Lade Aufgaben …';
 let timedOut=false;
 const deadline=setTimeout(()=>{timedOut=true;controller.abort()},10000);
 try{
  const d=await request('/api/ecosystem/roadmap',undefined,controller.signal);
  if(gen!==roadmapGeneration)return;
  if(!validRoadmapResponse(d))
   throw Error('Ungültige Roadmap-Antwort');
  outdatedRoadmapIDs.clear();roadmapTasks=d.tasks;roadmapListStale=false;recheckRoadmapPrompt(d.tasks);renderRoadmapExportFreshness();renderRoadmap(true);
  status.textContent=d.tasks.length===0?'Noch keine gespeicherten Aufgaben.':d.tasks.length+' gespeicherte Aufgaben';
 }catch(e){
  if(gen!==roadmapGeneration)return;
  if(timedOut){
   roadmapListStale=roadmapTasks!==null;renderRoadmapExportFreshness();
   status.textContent=roadmapTasks!==null
    ? 'Zeitlimit beim Laden erreicht. Letzter geladener Stand sichtbar.'
    : 'Zeitlimit beim Laden erreicht. Aufgaben erneut laden.';
  }else if(e.status===401||e.status===403){
   const restoreFocus=document.activeElement===btn||(hadRefreshFocus&&document.activeElement===document.body);
   clearRoadmapAccess();
   status.textContent='Zugriff verweigert. Prüfe den Server-Zugriffstoken.';
   if(restoreFocus)$('token').focus();
  }else{
   roadmapListStale=roadmapTasks!==null;renderRoadmapExportFreshness();
   status.textContent=roadmapTasks!==null
     ? 'Aktualisierung fehlgeschlagen. Letzter geladener Stand sichtbar; erneut versuchen.'
     : 'Aufgaben konnten nicht geladen werden. Erneut versuchen.';
  }
 }finally{clearTimeout(deadline);if(gen===roadmapGeneration){roadmapLoadController=null;btn.disabled=false;list.removeAttribute('aria-busy')}}

}
$('refreshRoadmap').onclick=loadRoadmap;
const dotState={selected:new Map(),portfolio:null,action:null};
const dotNode=(tag,value,css)=>{
 const node=document.createElement(tag);node.textContent=String(value??'');if(css)node.className=css;return node;
};
const dotRepoID=value=>typeof value==='string'&&/^[A-Za-z0-9_.-]+\/[A-Za-z0-9_.-]+$/.test(value)&&value.split('/').every(part=>part!=='.'&&part!=='..');
const dotText=value=>typeof value==='string'&&Boolean(value.trim());
const dotStrings=value=>Array.isArray(value)?value.filter(dotText):[];
const dotNumber=value=>Number.isSafeInteger(value)&&value>=0?String(value):'unbekannt';
const dotWarnings=(container,warnings)=>{for(const value of dotStrings(warnings))container.append(dotNode('p',value,'small'))};
function dotInvalidateAction(){
 dotState.action?.abort();dotState.action=null;
 $('dotResult').replaceChildren();$('dotResult').removeAttribute('aria-busy');$('dotActionStatus').textContent='';
}
function dotRefreshSelection(){
 const list=$('dotSelection');list.replaceChildren();
 for(const [key,name] of dotState.selected){
  const row=dotNode('li',name),remove=dotNode('button','Entfernen','dotAlt');
  remove.type='button';remove.setAttribute('aria-label',name+' aus Auswahl entfernen');
  remove.onclick=()=>dotSelectRepository(name,false);row.append(remove);list.append(row);
 }
 const n=dotState.selected.size,busy=dotState.action!==null;
 $('dotSelectionStatus').textContent=n+' von 3 ausgewählt.';
 $('dotPlan').disabled=!n||busy;$('dotWorkspace').disabled=!n||busy;
 for(const button of $('dotPortfolio').querySelectorAll('[data-dot-repo]')){
  const selected=dotState.selected.has(button.dataset.dotRepo.toLowerCase());
  button.disabled=!selected&&n>=3;
  button.setAttribute('aria-pressed',String(selected));
  button.textContent=selected?'Auswahl aufheben':'Für DOT auswählen';
  button.setAttribute('aria-label',button.textContent+': '+button.dataset.dotRepo);
 }
}
function dotSelectRepository(name,wanted){
 if(!dotRepoID(name))return;
 const key=name.toLowerCase();
 if(wanted&&dotState.selected.size<3)dotState.selected.set(key,name);
 else if(!wanted)dotState.selected.delete(key);
 dotInvalidateAction();dotRefreshSelection();
}
function resetDot(){
 dotState.portfolio?.abort();dotState.portfolio=null;
 dotState.selected.clear();dotInvalidateAction();dotRefreshSelection();
 $('dotPortfolio').replaceChildren();$('dotPortfolio').removeAttribute('aria-busy');$('dotPages').hidden=true;$('dotLoad').disabled=false;
 $('dotPrevious').onclick=null;$('dotNext').onclick=null;
 $('dotPortfolioStatus').textContent='Zugriff geändert: Portfolio erneut laden.';
}
$('token').addEventListener("input",resetDot);
$('openDot').onclick=()=>{selectTab('dot');$('dotHeading').focus()};
$('closeDot').onclick=()=>{selectTab('hub');$('openDot').focus()};
const dotFail=(e,kind)=>{
 if(e.status===401||e.status===403){resetDot();return 'Zugriff verweigert. Prüfe Server- und GitHub-Berechtigungen.'}
 if(e.status===429)return 'GitHub-Kontingent erreicht. Bitte später erneut versuchen.';
 if(e.status===503)return 'DOT oder GitHub-Zugang ist derzeit nicht verfügbar.';
 return kind+' fehlgeschlagen. Prüfe die Konfiguration und versuche es erneut.';
};
function dotDetailValues(card,label,value){
 const values=dotStrings(value);
 if(values.length)card.append(dotNode('p',label+': '+values.slice(0,20).join(', ')+(values.length>20?' · weitere nicht angezeigt':''),'small'));
}
function dotPortfolioCard(record){
 const card=dotNode('article','','repo'),title=dotNode('strong',record.name);card.append(title);
 card.append(dotNode('p',[record.category,record.visibility,record.default_branch].filter(dotText).join(' · '),'dotMeta'));
 const detail=dotNode('details','');
 detail.append(dotNode('summary','Analyse und Nachweise'));
 const facts=[
  'PRs: '+dotNumber(record.open_prs),'Issues: '+dotNumber(record.open_issues),
  'Größe (KB): '+dotNumber(record.size_kb),'Lizenz: '+(record.license||'unbekannt'),
  'CI: '+(record.ci||'unbekannt'),'Stand: '+(record.detail_status||'unbekannt'),
  'Revision: '+(record.revision||'unbekannt'),'Aktualisiert: '+(record.updated_at||'unbekannt')
 ];
 for(const item of facts)detail.append(dotNode('p',item,'small'));
 for(const [label,values] of [['Branches',record.branches],['Technik',record.stack],['Abhängigkeiten',record.dependencies],['Überschneidungen',record.overlaps],['Hinweise',record.signals]])dotDetailValues(detail,label,values);
 const btn=dotNode('button','Für DOT auswählen');btn.type='button';btn.dataset.dotRepo=record.name;
 btn.onclick=()=>dotSelectRepository(record.name,!dotState.selected.has(record.name.toLowerCase()));
 card.append(detail,btn);return card;
}
async function dotLoadPortfolio(offset=0){
 if(dotState.portfolio!==null)return;
 const ctrl=new AbortController(),generation=accessGeneration,status=$('dotPortfolioStatus');
 dotState.portfolio=ctrl;$('dotLoad').disabled=true;$('dotPages').hidden=true;
 $('dotPortfolio').setAttribute('aria-busy','true');status.textContent='Lese GitHub-Metadaten …';
 try{
  const results=await request('/api/dot/portfolio?offset='+offset+'&limit=10',null,ctrl.signal);
  if(ctrl!==dotState.portfolio||generation!==accessGeneration)return;
  if(!Array.isArray(results?.repositories)||results.repositories.length>10||!results.repositories.every(r=>dotRepoID(r?.name))
    ||new Set(results.repositories.map(r=>r.name.toLowerCase())).size!==results.repositories.length)
   throw Error('Ungültige Portfolio-Antwort');
  $('dotPortfolio').replaceChildren();
  status.textContent=dotNumber(results.total)+' sichtbare Repositories · '+(results.scope||'Lesende Analyse');
  if(!results.repositories.length)$('dotPortfolio').append(dotNode('p','Keine Repositories auf dieser Seite.'));
  for(const record of results.repositories)$('dotPortfolio').append(dotPortfolioCard(record));
  dotWarnings($('dotPortfolio'),results.warnings);
  const next=Number.isSafeInteger(results.next_offset)&&results.next_offset>offset?results.next_offset:null;
  $('dotPrevious').disabled=offset===0;$('dotNext').disabled=next===null;
  $('dotPages').hidden=offset===0&&next===null;
  $('dotPrevious').onclick=()=>dotLoadPortfolio(Math.max(0,offset-10));
  $('dotNext').onclick=()=>{if(next!==null)dotLoadPortfolio(next)};
  dotRefreshSelection();
 }catch(e){if(ctrl===dotState.portfolio&&generation===accessGeneration){
  $('dotPortfolio').replaceChildren();status.textContent=dotFail(e,'Portfolio-Analyse');
 }}finally{if(ctrl===dotState.portfolio&&generation===accessGeneration){
  dotState.portfolio=null;$('dotLoad').disabled=false;$('dotPortfolio').removeAttribute('aria-busy');
 }}
}
$('dotLoad').onclick=()=>dotLoadPortfolio();
function dotCleanupView(result,data){
 if(data?.mode!=='dry-run'||!Array.isArray(data.actions)||data.audit_status!=='stored'
   ||typeof data.audit_id!=='string'||!/^[a-f0-9]{64}$/.test(data.audit_id))throw Error('Vorschau ohne gültigen Audit-Beleg');
 result.append(dotNode('h3','Dry-Run: keine Änderungen'),dotNode('p','Plan-ID: '+(data.id||'nicht angegeben'),'small'),
   dotNode('p','Audit-Beleg: '+data.audit_id,'small'));
 if(!data.actions.length)result.append(dotNode('p','Keine Aufräumhinweise für diese Auswahl.'));
 for(const action of data.actions){
  const card=dotNode('article','','repo');
  card.append(dotNode('strong',[action.risk,action.kind,action.repository].filter(dotText).join(' · ')));
  for(const [label,v] of [['Begründung',action.reason],['Revision',action.revision],['Vorher',action.before],['Vorschlag',action.after],['Rückweg',action.rollback]]){
   if(dotText(v))card.append(dotNode('p',label+': '+v,'small'));
  }
  result.append(card);
 }
 dotWarnings(result,data.warnings);
}
function dotCopyBlock(out,label,text){
 if(!dotText(text))return;
 const field=document.createElement('textarea');field.readOnly=true;field.value=text;field.setAttribute('aria-label',label);
 const copy=dotNode('button',label+' kopieren','dotAlt'),state=dotNode('p','','small');
 state.setAttribute('role','status');copy.type='button';
 copy.onclick=async()=>{try{await navigator.clipboard.writeText(text);state.textContent='Kopiert.'}
  catch{field.focus();field.select();state.textContent='Automatisches Kopieren nicht verfügbar. Text ist zur manuellen Kopie markiert.'}};
 out.append(field,copy,state);
}
function dotWorkspaceView(result,data,selection){
 if(data?.mode!=='read-only-snapshot'||!Array.isArray(data.repositories)||data.repositories.length!==selection.length||
  !data.repositories.every(r=>dotRepoID(r?.repository)&&selection.some(v=>v.toLowerCase()===r.repository.toLowerCase())
      &&typeof r.revision==='string'&&/^[0-9a-f]{40}$/.test(r.revision)&&Array.isArray(r.files)&&Array.isArray(r.suggestions))
  ||new Set(data.repositories.map(r=>r.repository.toLowerCase())).size!==selection.length)
  throw Error('Ungültiger DOT-Snapshot');
 result.append(dotNode('h3','Lesende DOT-Snapshots'),dotNode('p','Dateipfade und Ideen, ohne Dateiinhalte, Codeausführung oder Repository-Erstellung.'));
 for(const record of data.repositories){
  const card=dotNode('article','','repo');card.append(dotNode('strong',record.repository));
  card.append(dotNode('p',record.default_branch+' · '+record.revision,'small'));
  const detail=dotNode('details','');
  detail.append(dotNode('summary','Dateibaum ('+record.files.length+' Dateipfade)'));
  if(record.tree_truncated||record.files.length>250)
   detail.append(dotNode('p','Die Anzeige ist begrenzt; weitere Dateien dürfen nicht als geprüft gelten.','small'));
  const list=dotNode('ul','','dotList');
  for(const f of record.files.slice(0,250)){if(dotText(f?.path))list.append(dotNode('li',f.path+' · '+dotNumber(f.size)+' Bytes','small'))}
  detail.append(list);card.append(detail);
  for(const suggestion of record.suggestions){
   const item=dotNode('details','');item.append(dotNode('summary',[suggestion.kind,suggestion.title].filter(dotText).join(' · ')));
   dotDetailValues(item,'Nachweise',suggestion.evidence);
   dotCopyBlock(item,'Spec-Kit-Spezifikation',suggestion.spec_md);
   dotCopyBlock(item,'Spec-Kit-Aufgaben',suggestion.tasks_md);
   card.append(item);
  }
  result.append(card);
 }
 dotWarnings(result,data.warnings);
}
async function dotAction(kind){
 if(dotState.action||!dotState.selected.size)return;
 const ctrl=new AbortController(),generation=accessGeneration,status=$('dotActionStatus'),result=$('dotResult');
 const selection=[...dotState.selected.values()];dotState.action=ctrl;dotRefreshSelection();
 result.replaceChildren();result.setAttribute('aria-busy','true');
 status.textContent=kind==='plan'?'Erstelle lesende Vorschau …':'Lade revisionsgebundene Dateiübersicht …';
 try{
  const path=kind==='plan'?'/api/dot/cleanup/plan':'/api/dot/workspace';
  const data=await request(path,{repositories:selection},ctrl.signal);
  if(ctrl!==dotState.action||generation!==accessGeneration)return;
  const output=document.createDocumentFragment();
  if(kind==='plan')dotCleanupView(output,data);else dotWorkspaceView(output,data,selection);
  result.replaceChildren(output);
  status.textContent=kind==='plan'?'Vorschau bereit. Keine GitHub-Änderungen ausgeführt.':'Lesende DOT-Snapshots bereit.';
 }catch(e){if(ctrl===dotState.action&&generation===accessGeneration)status.textContent=dotFail(e,'DOT-Anfrage')}
 finally{if(ctrl===dotState.action&&generation===accessGeneration){
  dotState.action=null;result.removeAttribute('aria-busy');dotRefreshSelection();
 }}
}
$('dotPlan').onclick=()=>dotAction('plan');
$('dotWorkspace').onclick=()=>dotAction('workspace');

$('connect').addEventListener('click',refreshHunterCatalog);
if($('token').value)refreshHunterCatalog();
setInterval(refreshHunterCatalog,300000);
$('token').addEventListener('input',()=>{
 resetHunterCatalog();
 sessionStorage.removeItem('nf-token');accessGeneration++;cancelProviderCheck();cancelInventoryRefresh();cancelRoadmapLoad();resetChatRequest();$('syncRepos').disabled=false;cancelScan();resetCapabilities();repositories=[];selectedRepo=null;orbitRepoId=null;repoPage=0;messages.length=0;
 clearMatchResults();refreshMatchProjects();refreshNetworkLanguages();$('repoSearch').value='';$('networkSearch').value='';renderNetwork();renderRepos();
 $('scanPanel').hidden=true;$('scanStatus').textContent='';$('scanResult').textContent='';$('history').replaceChildren();$('exportChat').disabled=true;$('prompt').value='';$('chatStatus').textContent='';$('chatContextStatus').textContent='';
 clearRoadmapAccess();$('roadmapStatus').textContent='Zugriff geändert: Aufgaben erneut laden.';
 $('repoList').removeAttribute('aria-busy');
 $('inventoryStatus').textContent='Zugriff geändert: Projekte erneut synchronisieren.';
 $('status').textContent='Zugriff geändert: Verbindung erneut prüfen.';$('modelEvidence').textContent='';
});

</script></body></html>`
