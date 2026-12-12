const {test}=require('node:test');
const assert=require('node:assert/strict');
const {createDesktop}=require('./model.js');
const rect={x:10,y:20,width:400,height:300};
test('focus and unique windows',()=>{const d=createDesktop();d.open('a',rect);d.open('b',rect);assert.equal(d.windows.size,2);d.focus('a');assert.ok(d.windows.get('a').z>d.windows.get('b').z);d.open('a',rect);assert.equal(d.windows.size,2);});
test('workspace isolation and task restore',()=>{const d=createDesktop();d.open('a',rect);d.switchWorkspace(1);d.open('b',rect);assert.deepEqual(d.visible().map(w=>w.id),['b']);d.open('a',rect);assert.equal(d.active(),0);d.minimize('a');assert.equal(d.visible().length,0);d.open('a',rect);assert.equal(d.visible().length,1);d.close('a');assert.equal(d.visible().length,0);assert.throws(()=>d.switchWorkspace(4));});
test('move resize maximize restore',()=>{const d=createDesktop();d.open('a',rect);d.move('a',50,70);d.resize('a',500,400);d.maximize('a',1200,700);assert.deepEqual(d.windows.get('a').rect,{x:0,y:0,width:1200,height:700});d.move('a',3,4);d.maximize('a',1200,700);assert.deepEqual(d.windows.get('a').rect,{x:50,y:70,width:500,height:400});});
