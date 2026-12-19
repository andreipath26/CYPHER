const test = require("node:test");
const assert = require("node:assert/strict");
const vm = require("node:vm");
const fs = require("node:fs");

const source = fs.readFileSync("internal/desktop/assets/desktop.js", "utf8");

test("System Information projects live virtual state and has an explicit app route", () => {
  const start = source.indexOf("function systemInfoApp(");
  const end = source.indexOf("\nfunction appBody(", start);
  assert.ok(start >= 0 && end > start, "System Information renderer exists");
  const state = {
    Profile: "audit-profile",
    Session: "ACTIVE",
    Workspace: 2,
    Windows: { files: { Minimized: false }, terminal: { Minimized: true } },
    Files: { "/home/operative/a.txt": {}, "/home/operative/b.txt": {} },
    Processes: { terminal: {}, monitor: {} },
    System: { VolumeLocked: true },
    Revision: 17,
  };
  const node = (tag, text, cls) => ({
    tag,
    text: text === undefined ? "" : String(text),
    cls,
    children: [],
    append(...children) { this.children.push(...children); },
  });
  const b = node("body");
  const context = vm.createContext({ state, el: node, b });
  vm.runInContext(source.slice(start, end) + ";systemInfoApp(b)", context);
  const values = b.children[2].children.filter(x => x.tag === "dd").map(x => x.text);
  assert.deepEqual(values, ["audit-profile", "ACTIVE", "3 of 4", "1", "2", "2", "Locked", "17"]);
  const appBody = source.slice(end);
  assert.match(appBody, /else if\(id==="about"\)systemInfoApp\(b\)/);
  assert.match(appBody, /else throw new Error\("Unsupported application: "\+id\)/);
  assert.doesNotMatch(appBody, /Development workstation · G02 accepted/);
});

test("Settings does not expose a voice volume control before voice playback exists", () => {
  const appBody = source.slice(source.indexOf("function appBody("));
  assert.doesNotMatch(appBody, /Voice \(future recordings\)/);
  assert.doesNotMatch(appBody, /\["Voice","Voice","voice"\]/);
  assert.match(appBody, /\["Ambience","Ambience","ambience"\]/);
  assert.match(appBody, /\["Effects","Effects","effects"\]/);
});

test("reference panel CSS selectors remain valid ID selectors", () => {
  const css = fs.readFileSync("internal/desktop/assets/style.css", "utf8");
  for (const selector of ["#tasks{", "#virtual-clock{", "#brand i{"]) {
    assert.ok(css.includes(selector), `missing ${selector}`);
  }
  for (const invalid of [".#tasks{", ".#virtual-clock{", ".#brand i{"]) {
    assert.ok(!css.includes(invalid), `malformed selector remains: ${invalid}`);
  }
});

test("Monaco acquisition controls reflect discovered/scanned hosts, route prerequisites and canonical paths", async () => {
  const start = source.indexOf("function operationButton(");
  const end = source.indexOf("\nfunction parent(", start);
  assert.ok(start >= 0 && end > start);
  const calls = [];
  const node = (tag, text, cls) => ({
    tag, text: text === undefined ? "" : String(text), cls, children: [], attrs: {},
    setAttribute(name, value) { this.attrs[name] = value; },
    append(...children) { this.children.push(...children); },
  });
  const button = (text, fn, label) => {
    const n = node("button", text);
    n.onclick = fn;
    n.setAttribute("aria-label", label);
    return n;
  };
  const ops = {
    Discovered: { "auction.example": true, "registry.example": true, "archive.example": true },
    Scanned: { "auction.example": true, "archive.example": true },
    Acquired: { "document-a": true }, Trace: 30, Log: [],
  };
  const c = { ID: "m01-monaco", Attempt: "attempt", Reads: {} };
  const state = { Mission: { ID: c.ID, Attempt: c.Attempt, Status: "ACTIVE", Operations: ops }, Investigation: c };
  const net = {
    Hosts: [
      { ID: "auction.example", Name: "Auction records", Allowed: true, Links: ["registry.example"] },
      { ID: "registry.example", Name: "Registry", Allowed: true },
      { ID: "archive.example", Name: "Archive", Allowed: true },
      { ID: "private.example", Name: "Private", Allowed: false },
    ],
    Sources: [
      { ID: "seating", Host: "auction.example", Path: "/opt/bureau/monaco/seating.txt" },
      { ID: "correspondence", Host: "registry.example", Path: "/opt/bureau/monaco/correspondence.txt" },
      { ID: "time-register", Host: "registry.example", Path: "/opt/bureau/monaco/time-register.txt" },
      { ID: "document-a", Host: "archive.example", Path: "/opt/bureau/monaco/lot17-a.txt" },
      { ID: "document-b", Host: "archive.example", Path: "/opt/bureau/monaco/lot17-b.txt" },
    ],
  };
  const ctx = vm.createContext({
    state, net, c, el: node, btn: button, basename: p => p.split("/").pop(),
    row: (...children) => Object.assign(node("div"), { children }),
    operationOut: "", operationReadSource: "", operationReadText: "", caseNet: net,
    call: async (kind, fields, after) => {
      calls.push({ kind, fields });
      if (after) after(kind === "whaxon.network" ? JSON.stringify(net) : "canonical result");
      return { State: state };
    },
  });
  const funcs = source.slice(start, end);
  vm.runInContext(funcs + ";globalThis.renderOps=(body)=>monacoNetworkPanel(body,net,c,false)", ctx);
  const body = node("body");
  const walk = function* (n) { yield n; for (const child of n.children) yield* walk(child); };
  const find = (label, root = body) => [...walk(root)].find(n => n.attrs["aria-label"] === label);
  ctx.renderOps(body);
  assert.equal(find("Scan registry.example").disabled, false);
  assert.equal(find("Scan archive.example").disabled, true);
  assert.equal(find("Interview Seating register").disabled, false);
  assert.equal(find("Interview Courier correspondence").disabled, true);
  assert.match(find("Interview Courier correspondence").title, /seating register/);
  assert.ok(!find("Quiet retrieval Independent chronology"), "unscanned technical sources are not exposed");
  assert.ok(!find("Quiet retrieval Lot 17 A"), "acquired source does not offer re-acquisition");
  assert.equal(find("Quiet retrieval Lot 17 B").disabled, false);
  await find("Quiet retrieval Lot 17 B").onclick();
  assert.equal(calls.at(-1).kind, "operation.acquire");
  assert.equal(calls.at(-1).fields.Target, "document-b");
  assert.equal(calls.at(-1).fields.Text, "quiet");
  await find("Read Lot 17 A").onclick();
  assert.equal(calls.at(-1).kind, "file.read");
  assert.equal(calls.at(-1).fields.Path, "/opt/bureau/monaco/lot17-a.txt");
  await find("Scan registry.example").onclick();
  assert.equal(calls.at(-2).kind, "operation.scan");
  assert.equal(calls.at(-1).kind, "whaxon.network", "a scan refreshes the discovered network");
  c.Reads.seating = true;
  const secondBody = node("body"); ctx.renderOps(secondBody);
  assert.equal(find("Interview Courier correspondence", secondBody).disabled, false);
});
