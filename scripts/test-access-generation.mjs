import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import vm from "node:vm";

const ui = readFileSync(new URL("../internal/server/ui.go", import.meta.url), "utf8");
const compatStart = ui.indexOf("function setChildren(");
const compatEnd = ui.indexOf("let hunterCatalogRequest=", compatStart);
assert.ok(compatStart >= 0 && compatEnd > compatStart);
const first = ui.indexOf("async function request(");
const last = ui.indexOf('// Keep the full', first);
const resetStart = ui.indexOf("let roadmapSaveRequest=");
const resetEnd = ui.indexOf("async function saveRoadmap", resetStart);
assert.ok(resetStart >= 0 && resetEnd > resetStart);
const hunterStart = ui.indexOf("let hunterCatalogRequest=");
const hunterEnd = ui.indexOf("async function refreshHunterCatalog", hunterStart);
assert.ok(hunterStart >= 0 && hunterEnd > hunterStart);
const inventoryStart = ui.indexOf("let inventoryRequest=");
const inventoryEnd = ui.indexOf("$('syncRepos').onclick", inventoryStart);
assert.ok(inventoryStart >= 0 && inventoryEnd > inventoryStart);
const chatStart = ui.indexOf("let chatRequest=");
const chatEnd = ui.indexOf("$('send').onclick", chatStart);
assert.ok(chatStart >= 0 && chatEnd > chatStart);
const previewState = ui.match(/^let matchGeneration=.*promptPreviewRevision=.*;$/m)?.[0];
assert.ok(previewState);
const accessStart = ui.indexOf("function clearRoadmapAccess()");
const accessEnd = ui.indexOf("function validRoadmapTimestamp", accessStart);
const loadStart = ui.indexOf("let roadmapLoadController=");
const loadEnd = ui.indexOf("async function loadRoadmap", loadStart);
assert.ok(accessStart >= 0 && accessEnd > accessStart && loadStart >= 0 && loadEnd > loadStart);
const firstInput = ui.indexOf("$('token').addEventListener('input'");
const lastInput = ui.indexOf("\n</script>", firstInput);
assert.ok(first >= 0 && last > first && firstInput >= 0 && lastInput > firstInput);

const make = () => ({ value: "", disabled: false, textContent: "", replaceChildren() {}, removeAttribute() {},
  addEventListener(type, cb) { this[type] = cb; } });
const elements = new Map();
const $ = id => { if (!elements.has(id)) elements.set(id, make()); return elements.get(id); };
const inflight = [], signals=[];
const context = vm.createContext({
  $, AbortController, setTimeout, clearTimeout, accessGeneration: 0, roadmapGeneration: 0, roadmapExportSnapshot: null, roadmapListStale: false, scanGeneration: 0, scanning: false,
  repositories: [], selectedRepo: null, repoPage: 0, messages: [],
  sessionStorage: { setItem() {}, removeItem() {} },
  cancelScan() {}, resetCapabilities() {}, resetRoadmapList() {}, clearMatchResults() {}, refreshMatchProjects() {}, refreshNetworkLanguages() {},
  renderNetwork() {}, renderRepos() {},
  fetch: (_path,{signal}) => new Promise(resolve => {signals.push(signal);inflight.push(resolve)}),
});
vm.runInContext(ui.slice(compatStart,compatEnd) + ui.slice(chatStart,chatEnd) + ui.slice(inventoryStart,inventoryEnd) + previewState + "\n" + ui.slice(first,last) + ui.slice(resetStart,resetEnd) + ui.slice(accessStart,accessEnd) + ui.slice(loadStart,loadEnd) + ui.slice(hunterStart,hunterEnd) + ui.slice(firstInput,lastInput), context);

function setToken(token) {
  $("token").value = token;
  $("token").input();
}
vm.runInContext('pendingRoadmapSave={sample:true}; roadmapLoadController={abort(){ this.called=true }}; globalThis.previousRoadmapLoad=roadmapLoadController', context);
$("roadmapRetry").hidden = false;
vm.runInContext('inventoryRequest={abort(){this.called=true}};globalThis.previousInventory=inventoryRequest', context);
setToken("first");
assert.equal(vm.runInContext('previousInventory.called', context), true);
assert.equal(vm.runInContext('inventoryRequest', context), null);
assert.equal($("roadmapRetry").hidden, true);
assert.equal(vm.runInContext('pendingRoadmapSave', context), null);
assert.equal(vm.runInContext('roadmapLoadController', context), null);
assert.equal(vm.runInContext('previousRoadmapLoad.called', context), true);
const old = $("connect").onclick();
setToken("second");
setToken("first");
const fresh = $("connect").onclick();
inflight[1]({ ok: true, json: async () => ({ evidence:"configuration_only", configured_route_count:1, providers: [{ name: "NEW DATA", model: "fixture" }] }) });
await fresh;
const expected = $("status").textContent;
assert.match(expected, /NEW DATA/);
inflight[0]({ ok: true, json: async () => ({ evidence:"configuration_only", configured_route_count:1, providers: [{ name: "OLD DATA", model: "fixture" }] }) });
await old;
assert.equal($("status").textContent, expected);
assert.doesNotMatch($("status").textContent, /OLD DATA/);

const oldFailure = $("connect").onclick();
setToken("another");
inflight[2]({ ok: false, status: 401, json: async () => ({ error: "OLD LOCAL ERROR" }) });
await oldFailure;
assert.match($("status").textContent, /Zugriff geändert/);
assert.doesNotMatch($("status").textContent, /OLD LOCAL ERROR/);
assert.equal(signals[0].aborted,true);
assert.equal(signals[2].aborted,true);
const firstSameSession=$("connect").onclick();
const secondSameSession=$("connect").onclick();
assert.equal(signals[3].aborted,true);
assert.equal(signals[4].aborted,false);
inflight[4]({ok:true,json:async()=>({evidence:"configuration_only",configured_route_count:1,providers:[{name:"CURRENT ONLY",model:"fixture"}]})});
await secondSameSession;
inflight[3]({ok:true,json:async()=>({evidence:"configuration_only",configured_route_count:1,providers:[{name:"LATE OLD",model:"fixture"}]})});
await firstSameSession;
assert.match($("status").textContent,/CURRENT ONLY/);
assert.doesNotMatch($("status").textContent,/LATE OLD/);
console.log("PASS: canceled checks cannot overwrite a new access session or a newer check");

const fallback = vm.runInContext(`(() => {
  const existing = { id: "old" }, next = { id: "next" }, second = { id: "second" };
  const nodes = [existing];
  const parent = {
    get firstChild(){return nodes[0]},
    removeChild(child){if(child!==nodes.shift())throw Error("wrong child removed")},
    appendChild(child){nodes.push(child)},
  };
  setChildren(parent,next,second);
  const added=nodes.map(node=>node.id).join(",");
  setChildren(parent);
  return added==="next,second" && nodes.length===0 &&
    !hasOwn(Object.create({ operation: true }),"operation") &&
    hasOwn(Object.assign(Object.create(null),{operation:true}),"operation");
})()`, context);
assert.equal(fallback,true);
console.log("PASS: older DOM fallback and own-property checks preserve their contracts");
