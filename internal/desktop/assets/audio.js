// Original synthesized workstation audio. No microphone, device telemetry,
// external media, copyrighted recordings, or real-host activity.
const workstationAudio=(()=>{
 let ctx=null,hum=null,humGain=null,lastAt=-1000,profile="",seen=0,ambientState="";
 const AC=window.AudioContext||window.webkitAudioContext;
 const prefs=s=>s.Settings.Audio||{Ambience:15,Effects:35,Voice:70,ReducedMotion:false,AtmosphereDisabled:false};
 function stop(){if(hum){try{hum.stop();hum.disconnect();humGain.disconnect()}catch(_){};hum=null;humGain=null}if(ctx&&ctx.state==="running")ctx.suspend().catch(()=>{});ambientState=""}
 async function unlock(force=false){if(!AC||!state||state.Session!=="ACTIVE"||(!force&&!state.Settings.Sound))return;try{if(!ctx)ctx=new AC();if(profile!==state.Profile){profile=state.Profile;seen=Math.max(0,...(state.Notices||[]).map(n=>n.Sequence))}await ctx.resume();if(!force)update(state,[])}catch(_){}}
 function tone(freq,duration,amp,offset=0){if(!ctx||ctx.state!=="running"||amp<=0)return;const t=ctx.currentTime+offset,o=ctx.createOscillator(),g=ctx.createGain();o.type="sine";o.frequency.value=freq;g.gain.setValueAtTime(0,t);g.gain.linearRampToValueAtTime(amp,t+.015);g.gain.exponentialRampToValueAtTime(.0001,t+duration);o.connect(g);g.connect(ctx.destination);o.start(t);o.stop(t+duration+.01);o.onended=()=>{o.disconnect();g.disconnect()}}
 function mode(s){const m=s.Mission;if(m){if(["COMPLETED","FAILED","RECOVERY"].includes(m.Status))return "aftermath";if(m.Status==="ACTIVE"){if(m.Heat>=2||m.ElapsedMS>=2430000)return "critical";if(m.Heat>=1||m.ElapsedMS>=2025000)return "elevated"}}const c=s.Investigation,b=s.Marlowe?.Beat;if(!c)return "ordinary";if(c.Submitted)return "aftermath";if(b?.Attempt===c.Attempt){if(b.SilenceDue)return "critical";if(b.Tier>=2)return "elevated"}return "ordinary"}
 function update(s,cues){
  if(!s)return;const p=prefs(s),m=mode(s),desk=document.querySelector("#desk"),label=document.querySelector("#workstation-state");
  if(desk){desk.dataset.atmosphere=p.AtmosphereDisabled?"ordinary":m;desk.classList.toggle("reduced-motion",p.ReducedMotion)}if(label)label.textContent="WORKSTATION · "+m.toUpperCase();
  if(profile!==s.Profile){profile=s.Profile;seen=Math.max(0,...(s.Notices||[]).map(n=>n.Sequence));stop();cues=[]}
  if(s.Session!=="ACTIVE"||!s.Settings.Sound||document.hidden){stop();seen=Math.max(seen,...(s.Notices||[]).map(n=>n.Sequence));return}
  if(!ctx||ctx.state!=="running")return;
  if(!hum&&p.Ambience>0){hum=ctx.createOscillator();hum.type="sine";humGain=ctx.createGain();humGain.gain.value=0;hum.connect(humGain);humGain.connect(ctx.destination);hum.start()}
  if(hum){hum.frequency.setTargetAtTime(m==="critical"?83:m==="elevated"?67:53,ctx.currentTime,.25);humGain.gain.setTargetAtTime(p.Ambience*.00032*(m==="critical"?.35:1),ctx.currentTime,.2)}
  const newNotices=(s.Notices||[]).filter(n=>n.Sequence>seen);seen=Math.max(seen,...newNotices.map(n=>n.Sequence));
  if(newNotices.some(n=>/Marlowe:|Secure Mail:|Secure Messenger:/.test(n.Text)))cues.push("transmission");
  if(ambientState!==m&&ambientState&&m==="aftermath")cues.push("recovery");ambientState=m;
  if(performance.now()-lastAt<750||!cues.length||p.Effects===0||m==="critical")return;
  lastAt=performance.now();const a=p.Effects*.0007;
  if(cues.includes("seal")){tone(540,.10,a);tone(720,.13,a,.12)}
  else if(cues.includes("transmission")){tone(440,.13,a);tone(660,.18,a,.16)}
  else if(cues.includes("recovery")){tone(330,.22,a);tone(440,.25,a,.23)}
  else if(cues.includes("activity"))tone(180,.055,a*.5);
 }
 document.addEventListener("pointerdown",unlock);document.addEventListener("keydown",unlock);document.addEventListener("visibilitychange",()=>{if(document.hidden)stop();else unlock()});
 return {update,stop,prefs,mode,unlock};
})();
