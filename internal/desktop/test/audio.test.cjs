const test=require("node:test"),assert=require("node:assert/strict"),vm=require("node:vm"),fs=require("node:fs");
test("workstation presentation, mute, audio cooldown and profile isolation",async()=>{
 let time=1000,tones=0,suspends=0;const listeners={};const desk={dataset:{},classList:{toggle(){}}},label={};
 class AC{constructor(){this.state="suspended";this.currentTime=0}async resume(){this.state="running"}async suspend(){this.state="suspended";suspends++}createOscillator(){return{frequency:{setTargetAtTime(){}},connect(){},disconnect(){},start(){tones++},stop(){}}}createGain(){return{gain:{setTargetAtTime(){},setValueAtTime(){},linearRampToValueAtTime(){},exponentialRampToValueAtTime(){}},connect(){},disconnect(){}}}}
 const state={Profile:"a",Session:"ACTIVE",Settings:{Sound:true},Notices:[],Investigation:null};
 const c=vm.createContext({window:{AudioContext:AC},document:{hidden:false,addEventListener:(k,v)=>listeners[k]=v,querySelector:k=>k==="#desk"?desk:label},state,performance:{now:()=>time}});
 vm.runInContext(fs.readFileSync("internal/desktop/assets/audio.js","utf8")+";globalThis.audio=workstationAudio",c);
 await listeners.pointerdown();assert.equal(tones,1);c.audio.update(state,["seal"]);assert.equal(tones,3);c.audio.update(state,["seal"]);assert.equal(tones,3);
 state.Investigation={Attempt:"a"};state.Marlowe={Beat:{Attempt:"a",Tier:2}};time+=1000;c.audio.update(state,[]);assert.equal(desk.dataset.atmosphere,"elevated");
 state.Marlowe.Beat.SilenceDue=100;c.audio.update(state,["seal"]);assert.equal(desk.dataset.atmosphere,"critical");assert.equal(tones,3);
 state.Settings.Sound=false;c.audio.update(state,["seal"]);assert.ok(suspends>0);
 state.Settings.Audio={AtmosphereDisabled:true,ReducedMotion:true,Ambience:0,Effects:0,Voice:0};c.audio.update(state,[]);assert.equal(desk.dataset.atmosphere,"ordinary");assert.match(label.textContent,/CRITICAL/);
});

test("audio enable resumes during the sound-toggle gesture",async()=>{
 let resumes=0,oscillators=0;
 class AC{constructor(){this.state="suspended";this.currentTime=0}async resume(){resumes++;this.state="running"}async suspend(){this.state="suspended"}createOscillator(){return{frequency:{setTargetAtTime(){}},connect(){},disconnect(){},start(){oscillators++},stop(){}}}createGain(){return{gain:{setTargetAtTime(){}},connect(){},disconnect(){}}}}
 const state={Profile:"a",Session:"ACTIVE",Settings:{Sound:false,Audio:{Ambience:15,Effects:35,Voice:70}},Notices:[],Investigation:null};
 const c=vm.createContext({window:{AudioContext:AC},document:{hidden:false,addEventListener(){},querySelector(){return null}},state,performance:{now:()=>1000}});
 vm.runInContext(fs.readFileSync("internal/desktop/assets/audio.js","utf8")+";globalThis.audio=workstationAudio",c);
 await c.audio.unlock(true);
 assert.equal(resumes,1);
 state.Settings.Sound=true;c.audio.update(state,[]);
 assert.equal(oscillators,1,"ambience starts immediately after sound is enabled");
});
