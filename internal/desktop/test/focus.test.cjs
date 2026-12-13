const test=require("node:test"),assert=require("node:assert/strict"),vm=require("node:vm"),fs=require("node:fs");
test("state rerender restores keyboard focus to the same control",()=>{
 const oldButton={tagName:"BUTTON",id:"",textContent:"Apply",getAttribute:()=>null,closest:()=>oldSection};
 const oldSection={dataset:{app:"settings"},querySelectorAll:()=>[oldButton]};
 const newButton={tagName:"BUTTON",id:"",textContent:"Apply",getAttribute:()=>null,focus(){document.activeElement=this}};
 const newSection={querySelectorAll:()=>[newButton]};
 const document={body:{},activeElement:oldButton,querySelector:()=>newSection};
 const root={contains:n=>n===oldButton};
 const source=fs.readFileSync("internal/desktop/assets/desktop.js","utf8");
 const start=source.indexOf("function captureFocus()");
 const end=source.indexOf("const localeCatalog",start);
 assert.ok(start>=0&&end>start,"focus helpers are present");
 const c=vm.createContext({root,document});
 vm.runInContext(source.slice(start,end)+";globalThis.focusHelpers={captureFocus,restoreFocus}",c);
 const saved=c.focusHelpers.captureFocus();
 document.activeElement=document.body;
 c.focusHelpers.restoreFocus(saved);
 assert.equal(document.activeElement,newButton);
});
