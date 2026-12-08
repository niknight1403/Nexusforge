import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import vm from "node:vm";

const ui = readFileSync(new URL("../internal/server/ui.go", import.meta.url), "utf8");
const first = ui.indexOf("function chatPayload(value)");
const last = ui.indexOf("$('send').onclick", first);
assert.ok(first >= 0 && last > first, "actual UI function not found");
const messages = [];
const context = vm.createContext({ TextEncoder, messages });
vm.runInContext(ui.slice(first,last), context);
for (let i=0;i<17;i++) {
  const priorLength=messages.length;
  const payload = context.chatPayload("Frage " + i);
  assert.equal(payload.messages.at(-1).content, "Frage " + i);
  assert.ok(payload.messages.length <= 30);
  assert.equal(payload.messages.length % 2, 1);
  assert.equal(messages.length, priorLength);
  messages.push({role:"user",content:"Frage "+i},{role:"assistant",content:"Antwort "+i});
}
assert.equal(messages.length,34);
assert.equal(context.chatPayload("Ende").messages[0].content,"Frage 3");

messages.splice(0, messages.length);
for (let i=0;i<8;i++) messages.push({role:"user",content:"🌌".repeat(4_000)},{role:"assistant",content:'"'.repeat(16_000)});
const multi = context.chatPayload("\\ Zeichen und nächster Auftrag");
assert.ok(new TextEncoder().encode(JSON.stringify(multi)).byteLength <= 65_536);
assert.ok(multi.messages.length < 17);
assert.throws(() => context.chatPayload("🌌".repeat(4_001)), /zu lang/);
const bareBytes=new TextEncoder().encode(JSON.stringify({messages:[{role:'user',content:''}]})).byteLength;
const escapedBudget=65_536-bareBytes;
const exact="\u0001".repeat(Math.floor(escapedBudget/6))+"x".repeat(escapedBudget%6);
messages.length=0;
assert.equal(new TextEncoder().encode(JSON.stringify(context.chatPayload(exact))).byteLength,65_536);
assert.throws(()=>context.chatPayload(exact+'x'),/zu lang/);
console.log("PASS: real UI payload builder, 17 turns, full local history, message pairs and UTF-8 byte budget");
