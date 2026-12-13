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
