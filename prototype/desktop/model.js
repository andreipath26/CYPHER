(function(root){
"use strict";
function createDesktop(){
 const windows=new Map(); let workspace=0,z=0;
 function open(id,rect){if(windows.has(id)){const w=windows.get(id);w.minimized=false;workspace=w.workspace;w.z=++z;return w;}const w={id,workspace,z:++z,minimized:false,maximized:false,rect:{...rect},restore:null};windows.set(id,w);return w;}
 function focus(id){const w=windows.get(id);if(w&&!w.minimized){workspace=w.workspace;w.z=++z;}return w;}
 function minimize(id){const w=windows.get(id);if(w)w.minimized=true;}
 function close(id){windows.delete(id);}
 function move(id,x,y){const w=windows.get(id);if(w&&!w.maximized){w.rect.x=Math.max(0,x);w.rect.y=Math.max(0,y);} }
 function resize(id,width,height){const w=windows.get(id);if(w&&!w.maximized){w.rect.width=Math.max(240,width);w.rect.height=Math.max(140,height);} }
 function maximize(id,width,height){const w=windows.get(id);if(!w)return;if(w.maximized){w.rect=w.restore;w.restore=null;w.maximized=false;}else{w.restore={...w.rect};w.rect={x:0,y:0,width,height};w.maximized=true;}focus(id);}
 function switchWorkspace(n){if(!Number.isInteger(n)||n<0||n>3)throw new RangeError("workspace");workspace=n;}
 return {open,focus,minimize,close,move,resize,maximize,switchWorkspace,windows,active:()=>workspace,visible:()=>Array.from(windows.values()).filter(w=>w.workspace===workspace&&!w.minimized)};
}
if(typeof module!=="undefined")module.exports={createDesktop};else root.CypherDesktop={createDesktop};
})(typeof globalThis!=="undefined"?globalThis:this);
