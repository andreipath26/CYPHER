// Run via TestDesktopMonacoBrowser; this drives actual rendered controls,
// never dispatches gameplay actions directly from the test script.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { chromium } = require('playwright');
const [url, route] = process.argv.slice(2);
const root = '/opt/bureau/monaco';

(async () => {
  const browser = await chromium.launch({ executablePath: process.env.CYPHER_CHROMIUM || undefined, headless: true });
  const context = await browser.newContext({ viewport: route==='compact'?{width:800,height:540}:{width:1672,height:941} });
  const page = await context.newPage();
  const faults = [], outbound = [];
  page.on('pageerror', e => faults.push(String(e)));
  const recent = [];
  page.on('request', r => {if(r.url().endsWith('/qa-bridge')&&r.method()==='POST'){try{const req=r.postDataJSON();recent.push(req.method==='Dispatch'?req.args[0].Kind+':'+(req.args[0].App||req.args[0].Target||''):req.method);if(recent.length>25)recent.shift();}catch{}}});
  page.on('dialog', d => d.accept());
  await page.route('**/*', req => {
    if (!req.request().url().startsWith(url + '/')) {outbound.push(req.request().url());return req.abort();}
    return req.continue();
  });
  page.setDefaultTimeout(15000);
  async function snapshot(label) {
    if (process.env.CYPHER_PLAYTEST_SCREENSHOTS) {
      const dir = path.resolve(process.env.CYPHER_PLAYTEST_SCREENSHOTS);
      fs.mkdirSync(dir, {recursive:true});
      await page.screenshot({path:path.join(dir,`${route}-${label}.png`)});
    }
  }
  async function dispatchObserved(kind, trigger, predicate = () => true, shouldFail = false) {
    const responsePromise = page.waitForResponse(r => {
      if (!r.url().endsWith('/qa-bridge') || r.request().method() !== 'POST') return false;
      try {const req = r.request().postDataJSON();return req.method === 'Dispatch' && req.args[0].Kind === kind && predicate(req.args[0]);} catch {return false;}
    });
    await trigger();
    const payload = await (await responsePromise).json();
    if (shouldFail) assert.ok(payload.error,`${kind} should be rejected`);
    else assert.ok(!payload.error,`${kind}: ${payload.error || ''}`);
    // Wait for corresponding asynchronous state-driven render, not an arbitrary sleep.
    await page.evaluate(async () => { await queue; });
    if (shouldFail) await page.locator('#error-announcer').filter({hasText:payload.error}).waitFor();
    return payload;
  }
  const task = app => page.locator(`#tasks [data-window-app="${app}"]`);
  const app = id => page.locator(`[data-app="${id}"]`);
  async function focus(id) {const r=await dispatchObserved('window.open',()=>task(id).click(),a=>a.App===id);const wins=Object.values(r.value.State.Windows).filter(w=>!w.Minimized&&w.Workspace===r.value.State.Workspace);assert.equal(wins.sort((a,b)=>b.Z-a.Z)[0].ID,id);}
  async function terminal(cmd, shouldFail = false) {
    const input=app('terminal').getByRole('textbox',{name:'Virtual terminal command'});
    const payload=await dispatchObserved('terminal.exec',async()=>{await input.fill(cmd);await input.press('Enter');}, a=>a.Text===cmd,shouldFail);
    if (!shouldFail && payload.value.Output) await app('terminal').locator('pre').filter({hasText:payload.value.Output.trim().split('\n').at(-1)}).waitFor();
    console.log(`${route}: ${cmd} => ${shouldFail ? payload.error : payload.value.Output || 'ok'}`);
    return payload.value;
  }
  try {
    await page.goto(url);
    await page.getByRole('dialog',{name:'Welcome to the workstation'}).waitFor();
    await snapshot('01-welcome');
    await dispatchObserved('window.open',()=>page.getByRole('button',{name:'Open VIOLETTA briefing'}).click(),a=>a.App==='mail');
    await page.getByRole('dialog').waitFor({state:'detached'});
    await app('mail').locator('pre').filter({hasText:'VIOLETTA / THE MIDNIGHT AUCTION'}).waitFor();
    if(route==='compact'){
      await snapshot('02-briefing');
      await page.getByRole('button',{name:'Applications⌄',exact:true}).click();
      const launcher=page.getByRole('textbox',{name:'Search applications'});await launcher.waitFor();await launcher.fill('WHAXON');
      await dispatchObserved('window.open',()=>page.locator('.launcher-items').getByRole('button',{name:'WHAXON'}).click(),a=>a.App==='whaxon');
    }else{await focus('whaxon');await snapshot('02-briefing');}
    await dispatchObserved('mission.accept',()=>app('whaxon').getByRole('button',{name:'Accept VIOLETTA',exact:true}).click());
    await app('whaxon').getByRole('button',{name:'Scan auction.example'}).waitFor();
    await snapshot('03-active');
    if(route==='compact') {
      const scanned=await dispatchObserved('operation.scan',()=>app('whaxon').getByRole('button',{name:'Scan auction.example'}).click(),a=>a.Target==='auction.example');
      assert.equal(scanned.value.State.Mission.Operations.Scanned['auction.example'],true);
      await snapshot('04-compact-scan');
      assert.deepEqual(outbound,[]);assert.deepEqual(faults,[]);
      console.log('compact 800x540: welcome, mail, app launcher, acceptance, scroll and scan succeeded');return;
    } else if(route==='forensic') {
      await focus('terminal');
      await dispatchObserved('window.maximize',()=>app('terminal').getByRole('button',{name:'Maximize or restore'}).click());
      await terminal('net status');
      await terminal(`cat ${root}/lot17-a.txt`,true);
      await terminal('net scan auction.example');
      await terminal('net scan archive.example');
      await terminal('net scan registry.example');
      await terminal('net acquire document-a burst');
      await terminal('net acquire document-b burst');
      await terminal(`cat ${root}/lot17-a.txt`);
      await terminal(`cat ${root}/lot17-b.txt`);
      const interrupted=await terminal('net acquire access-log burst');
      assert.equal(interrupted.State.Mission.Status,'RECOVERY');
      await snapshot('03b-trace-recovery');
      const recovered=await terminal('mission recover confirm');
      assert.equal(recovered.State.Mission.Status,'ACTIVE');
      assert.equal(recovered.State.Investigation.Reads['document-a'],true);
      await terminal('net acquire access-log quiet');
      await terminal('net acquire time-register quiet');
      await terminal(`cat ${root}/access-log.txt`);
      await terminal(`cat ${root}/time-register.txt`);
      for(const id of ['M01E','M01F']){await terminal(`whaxon validate ${id}`);await terminal(`whaxon seal ${id}`);}
      await terminal('mission progress');
      await snapshot('04-investigation');
      await dispatchObserved('window.maximize',()=>app('terminal').getByRole('button',{name:'Maximize or restore'}).click());
      await focus('whaxon');
    } else if(route==='social') {
      await dispatchObserved('window.maximize',()=>app('whaxon').getByRole('button',{name:'Maximize or restore'}).click());
      const button=name=>app('whaxon').getByRole('button',{name,exact:true});
      for(const host of ['auction.example','archive.example']) await dispatchObserved('operation.scan',()=>button('Scan '+host).click(), a=>a.Target===host);
      for(const label of ['Lot 17 A','Lot 17 B','Seating register','Courier correspondence']) {
        const interview=['Seating register','Courier correspondence'].includes(label);
        if(label==='Courier correspondence') await button('Interview Courier correspondence').isEnabled().then(v=>assert.equal(v,true));
        await dispatchObserved('operation.acquire',()=>button((interview?'Interview ':'Quiet retrieval ')+label).click());
        await dispatchObserved('file.read',()=>button('Read '+label).click());
      }
      await button('Findings').click();
      for(const id of ['M01C','M01D']) {
        const finding=app('whaxon').locator('.finding').filter({hasText:id+' ·'});
        await dispatchObserved('whaxon.validate',()=>finding.getByRole('button',{name:'Validate'}).click(),a=>a.Target===id);
        await dispatchObserved('whaxon.seal',()=>finding.getByRole('button',{name:'Seal evidence'}).click(),a=>a.Target===id);
      }
      await snapshot('04-investigation');
    }else{
      const button=name=>app('whaxon').getByRole('button',{name,exact:true});
      await dispatchObserved('window.maximize',()=>app('whaxon').getByRole('button',{name:'Maximize or restore'}).click());
      for(const host of ['auction.example','archive.example']) await dispatchObserved('operation.scan',()=>button('Scan '+host).click());
      for(const label of route==='decoy'?['Lot 17 A','Lot 17 B']:['Lot 17 A']){
        await dispatchObserved('operation.acquire',()=>button('Quiet retrieval '+label).click());
        await dispatchObserved('file.read',()=>button('Read '+label).click());
      }
    }
    await app('whaxon').getByRole('button',{name:'Reports',exact:true}).click();
    const choices={decoy:['Deliver document B to Bureau','send-b','sent-decoy',100],leak:['Release document A to rival','leak-a','leaked',0],gamble:['Deliver document A to Bureau','send-a','gambled',150]};
    const [label,target,outcome,payment]=choices[route]||['Deliver document A to Bureau','send-a','handed-real',600];
    const preview=await dispatchObserved('mission.preview',()=>app('whaxon').getByRole('button',{name:label}).click(), a=>a.Target===target);
    assert.ok(preview.value.State.Mission.Pending);
    const result=await dispatchObserved('mission.confirm',()=>app('whaxon').getByRole('button',{name:'Confirm irreversible decision'}).click());
    assert.equal(result.value.State.Mission.Outcome,outcome);
    assert.equal(result.value.State.Mission.Operations.Reward,payment);
    await dispatchObserved('mission.debrief',()=>app('whaxon').getByRole('button',{name:'Contract debrief'}).click());
    await snapshot('05-debrief');
    await dispatchObserved('mission.archive',()=>app('whaxon').getByRole('button',{name:'Archive operation'}).click());
    await page.reload();
    await page.locator('#tasks').waitFor();
    await focus('whaxon');
    await app('whaxon').getByRole('button',{name:'Continue campaign'}).waitFor();
    await snapshot('06-resume');
    assert.deepEqual(outbound,[],'game attempted to contact outside URL');
    assert.deepEqual(faults,[],'unhandled page exceptions');
    console.log(`${route}: actual rendered controls, archived ${outcome}, resumed campaign; no outbound requests or uncaught exceptions`);
  } catch(e) {console.error('Recent bridge requests:',recent,'page faults:',faults);await snapshot('FAILED');throw e;}
  finally {await browser.close();}
})().catch(err=>{console.error(err);process.exitCode=1;});
