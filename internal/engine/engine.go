package engine

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "math"
 "sort"
 "strings"
 "sync"
)

type Action struct {
 ID string
 Expected uint64
 Kind string
 Path string
 Target string
 Text string
 App string
 Number int
 DeltaMS int64
 Rect Rect
 Enabled bool
}
type Result struct { State State; Output string; Duplicate bool }
type Engine struct { mu sync.Mutex; state State; save func(State)error }
func Open(s State,save func(State)error)(*Engine,error){if err:=Validate(s);err!=nil{return nil,err};s.Settings.Language=effectiveLanguagePreference(s.Settings);return &Engine{state:Clone(s),save:save},nil}
func(e *Engine)Snapshot()State{e.mu.Lock();defer e.mu.Unlock();return Clone(e.state)}
func(e *Engine)Dispatch(a Action)(Result,error){
 e.mu.Lock();defer e.mu.Unlock();return e.dispatchLocked(a,"")
}
func(e *Engine)dispatchLocked(a Action,generated string)(Result,error){
 if !validID(a.ID)||len(a.Kind)>64||len(a.Text)>MaxFile||len(a.Path)>1024||len(a.Target)>1024||len(a.App)>128{return Result{},fmt.Errorf("invalid action")}
 b,_:=json.Marshal(a);h:=sha256.Sum256(b);digest:=hex.EncodeToString(h[:])
 for _,r:=range e.state.Receipts{if r.ID==a.ID{if r.Digest!=digest{return Result{},fmt.Errorf("action ID reused")};out:=r.Output;if e.state.Session!="ACTIVE"{out=""};return Result{Clone(e.state),out,true},nil}}
 if a.Expected!=e.state.Revision{return Result{},fmt.Errorf("stale revision: %d",e.state.Revision)}
 if e.state.Revision==math.MaxUint64{return Result{},fmt.Errorf("revision exhausted")}
 s:=Clone(e.state);var out string;var err error;if generated!=""{out,err=applyNeural(&s,a,generated)}else{out,err=apply(&s,a)};if err!=nil{return Result{},err}
 invalidateMission(&s);s.Revision++;recordSystem(&s,a.Kind);s.Receipts=append(s.Receipts,Receipt{a.ID,digest,s.Revision,out});for len(s.Receipts)>256||receiptBytes(s.Receipts)>2<<20{s.Receipts=s.Receipts[1:]}
 if err=Validate(s);err!=nil{return Result{},err}
 if e.save!=nil{if err=e.save(Clone(s));err!=nil{return Result{},fmt.Errorf("save failed: %w",err)}}
 e.state=s;return Result{Clone(s),out,false},nil
}
func notice(s *State,text string){s.Notices=append(s.Notices,Notice{s.Revision+1,text});if len(s.Notices)>128{s.Notices=s.Notices[len(s.Notices)-128:]}}
func setService(s *State,id string,running bool){p:=s.Processes[id];p.Running=running;s.Processes[id]=p}
func apply(s *State,a Action)(string,error){
 switch a.Kind{
 case "boot":if s.Session!="OFF"{return "",fmt.Errorf("already booted")};s.Session="LOGIN";setService(s,"init",true);return "",nil
 case "login":if s.Session!="LOGIN"{return "",fmt.Errorf("not at login")};s.Session="ACTIVE";setService(s,"desktop",true);notice(s,"Workstation session established");return "",nil
 case "unlock":if s.Session!="LOCKED"{return "",fmt.Errorf("not locked")};s.Session="ACTIVE";return "",nil
 case "shutdown","restart":if s.Session=="OFF"{return "",fmt.Errorf("already off")};redactVolumeReceipts(s);s.System.VolumeLocked=true;s.Clipboard="";if volumePath(s.CWD){s.CWD=Home};missionSessionBoundary(s);if s.Investigation!=nil{s.Investigation.Pending=""};s.Session="OFF";setService(s,"desktop",false);setService(s,"init",false);if a.Kind=="restart"{s.Session="LOGIN";setService(s,"init",true)};return "",nil
 }
 if s.Session!="ACTIVE"{return "",fmt.Errorf("active session required")}
 switch a.Kind{
 case "notices.clear":s.Notices=nil
 case "system.identity":return "operative (uid 1000) · groups: operative, bureau · no real host privileges",nil
 case "system.resources":b,_:=json.Marshal(Resources(*s));return string(b),nil
 case "extension.list","extension.pin","extension.unpin":return extensionAction(s,a)
 case "volume.lock":redactVolumeReceipts(s);s.System.VolumeLocked=true;if volumePath(s.CWD){s.CWD=Home}
 case "volume.unlock":if !a.Enabled{return "",fmt.Errorf("explicit virtual unlock required")};s.System.VolumeLocked=false
 case "addon.example","addon.inspect","addon.install","addon.list","addon.activate","addon.disable","addon.remove","addon.rollback","addon.stock":return addonAction(s,a)
 case "file.head","file.tail","file.tree","file.du","system.summary":return utility(s,a)
 case "photo.open":return photo(s,a)
 case "campaign.start":return startCampaign(s,a)
	case "campaign.status","campaign.next","campaign.side":return campaignAction(s,a)
 case "mission.offer","mission.status","mission.progress","mission.debrief","mission.archive","mission.connect","mission.accept","mission.preview","mission.confirm","mission.recover":return missionAction(s,a)
	case "mission.options":return missionAction(s,a)
 case "operation.status","operation.scan","operation.acquire","operation.cooldown":return operationAction(s,a)
 case "world.contacts","world.calendar","world.news","world.ledger","world.favors","contact.renounce","contact.chat","contact.interview","contact.clear","favor.offer","favor.accept","favor.decline","favor.settle","mail.attachment.list","mail.attachment.read","mail.attachment.save":return worldAction(s,a)
 case "marlowe.history","marlowe.history.read","marlowe.episodes","marlowe.memory","marlowe.forget","marlowe.proactive","marlowe.export":return dialogueAction(s,a)
 case "mail.list","mail.read","mail.archive","mail.draft","mail.send","browser.search","browser.go","browser.back","browser.forward","browser.bookmark","browser.page","marlowe.chat","marlowe.clear":return appsAction(s,a)
 case "terminal.exec":return terminal(s,a)
 case "whaxon.media.list","whaxon.media.open","whaxon.media.mark","whaxon.host","whaxon.export","whaxon.archive.read","whaxon.archive.artifact","whaxon.archive.proof","whaxon.catalog","whaxon.archive","whaxon.network","whaxon.index","whaxon.timeline","whaxon.debrief","whaxon.rubric","whaxon.proof.create","whaxon.proof.verify","whaxon.start","whaxon.scope","whaxon.findings","whaxon.evidence","whaxon.audit","whaxon.validate","whaxon.seal","whaxon.hypothesis","whaxon.link","whaxon.report.preview","whaxon.report.submit":return investigate(s,a)
 case "file.stat","file.hash","file.hex","file.diff","file.concat.hash","file.grep","file.search":return inspect(*s,a)
 case "lock":redactVolumeReceipts(s);s.System.VolumeLocked=true;s.Clipboard="";if volumePath(s.CWD){s.CWD=Home};missionSessionBoundary(s);if s.Investigation!=nil{s.Investigation.Pending=""};s.Session="LOCKED"
 case "logout":redactVolumeReceipts(s);s.System.VolumeLocked=true;s.Clipboard="";if volumePath(s.CWD){s.CWD=Home};missionSessionBoundary(s);if s.Investigation!=nil{s.Investigation.Pending=""};s.Session="LOGIN";setService(s,"desktop",false)
 case "tick":
  if a.DeltaMS<0||a.DeltaMS>60000||s.TimeMS>math.MaxInt64-a.DeltaMS{return "",fmt.Errorf("invalid clock increment")};advanceTime(s,a.DeltaMS)
 case "schedule.notice":
  if a.DeltaMS<=0||a.DeltaMS>86400000||s.TimeMS>math.MaxInt64-a.DeltaMS||len(a.Text)>1024||len(s.Scheduled)>=128{return "",fmt.Errorf("invalid scheduled notice")};for _,event:=range s.Scheduled{if event.ID==a.ID{return "",fmt.Errorf("event exists")}};s.Scheduled=append(s.Scheduled,Scheduled{a.ID,s.TimeMS+a.DeltaMS,a.Text})
 case "workspace":if a.Number<0||a.Number>3{return "",fmt.Errorf("invalid workspace")};s.Workspace=a.Number
 case "workspace.monaco":return monacoWorkspace(s,a)
 case "window.open":
  if !apps[a.App]{return "",fmt.Errorf("unknown application")};w,ok:=s.Windows[a.App];if !ok{if !validRect(a.Rect){return "",fmt.Errorf("invalid geometry")};w=Window{ID:a.App,Workspace:s.Workspace,Rect:a.Rect}};w.Minimized=false;focus(s,&w);s.Windows[a.App]=w
 case "window.focus","window.close","window.minimize","window.rect","window.maximize","window.workspace":
  w,ok:=s.Windows[a.App];if !ok{return "",fmt.Errorf("unknown window")}
  switch a.Kind{case "window.close":delete(s.Windows,a.App);return "",nil;case "window.focus":w.Minimized=false;focus(s,&w);case "window.minimize":w.Minimized=true;case "window.rect":if w.Restore!=nil||!validRect(a.Rect){return "",fmt.Errorf("invalid geometry")};w.Rect=a.Rect;focus(s,&w);case "window.maximize":if w.Restore!=nil{w.Rect=*w.Restore;w.Restore=nil}else{if !validRect(a.Rect){return "",fmt.Errorf("invalid geometry")};r:=w.Rect;w.Restore=&r;w.Rect=a.Rect};focus(s,&w);case "window.workspace":if a.Number<0||a.Number>3{return "",fmt.Errorf("invalid workspace")};w.Workspace=a.Number;focus(s,&w)}
  s.Windows[a.App]=w
 case "presentation.status","settings.audio","settings.motion","settings.atmosphere":return presentationAction(s,a)
 case "settings.theme":if a.Text!="stock"&&a.Text!="contrast"{return "",fmt.Errorf("unknown theme")};s.Settings.Theme=a.Text
 case "settings.wallpaper":if a.Text!="night"&&a.Text!="plain"{return "",fmt.Errorf("unknown wallpaper")};s.Settings.Wallpaper=a.Text
 case "settings.sound":s.Settings.Sound=a.Enabled
 case "settings.font":if a.Number<10||a.Number>24{return "",fmt.Errorf("invalid font size")};s.Settings.FontSize=a.Number
 case "settings.language":if a.Text!=""&&!supportedLanguage(a.Text){return "",fmt.Errorf("unsupported language")};s.Settings.Language=a.Text;if s.Settings.Language==""{s.Settings.Language="en"}
 case "clipboard.set":s.Clipboard=a.Text
 case "clipboard.get":return s.Clipboard,nil
 case "file.list","file.read","file.cwd","file.mkdir","file.create","file.write","file.trash","file.move","file.copy","file.chmod","file.chgrp":
  p,err:=Resolve(s.CWD,a.Path);if err!=nil{return "",err}
  switch a.Kind {
  case "file.list":entries,err:=List(*s,p);return strings.Join(entries,"\n"),err
  case "file.read":n,err:=Read(*s,p);if err!=nil{return "",err};if n.Directory{return "",fmt.Errorf("is a directory")};observe(s,p,n);return n.Text,nil
  case "file.cwd":n,err:=Read(*s,p);if err!=nil||!n.Directory||!access(n,1){return "",fmt.Errorf("directory inaccessible")};s.CWD=p;return p,nil
  case "file.mkdir","file.create","file.write":
   if err:=writableParent(*s,p);err!=nil{return "",err};old,exists:=s.Files[p];if exists&&(a.Kind!="file.write"||old.Directory||!access(old,2)){return "",fmt.Errorf("file exists or not writable")}
   n:=Node{Directory:a.Kind=="file.mkdir",Owner:"operative",Mode:0600,Modified:s.TimeMS};if n.Directory{n.Mode=0700}else{n.Text=a.Text};if exists{n.Owner=old.Owner;n.Mode=old.Mode;n.Group=old.Group};s.Files[p]=n
  case "file.chgrp":
   if p==Vault||!mutable(p)||traverse(*s,p)!=nil||(a.Text!="operative"&&a.Text!="bureau"){return "",fmt.Errorf("permission denied")};n,ok:=s.Files[p];if !ok||n.Owner!="operative"{return "",fmt.Errorf("permission denied")};n.Group=a.Text;n.Modified=s.TimeMS;s.Files[p]=n
  case "file.chmod":
   if p==Vault||!mutable(p)||traverse(*s,p)!=nil||a.Number<0||a.Number>0777{return "",fmt.Errorf("permission denied")};n,ok:=s.Files[p];if !ok||n.Owner!="operative"{return "",fmt.Errorf("permission denied")};n.Mode=uint32(a.Number);n.Modified=s.TimeMS;s.Files[p]=n
  case "file.copy":
   if p=="/"||p==Home||p==Vault{return "",fmt.Errorf("protected source")};if _,err:=Read(*s,p);err!=nil{return "",err};dest,err:=Resolve(s.CWD,a.Target);if err!=nil{return "",err};if dest==p||strings.HasPrefix(dest,p+"/"){return "",fmt.Errorf("invalid destination")};if err=writableParent(*s,dest);err!=nil{return "",err};nodes:=map[string]Node{};for k:=range s.Files{if k==p||strings.HasPrefix(k,p+"/"){v,err:=Read(*s,k);if err!=nil||(v.Directory&&!access(v,1)){return "",fmt.Errorf("source inaccessible")};q:=dest+strings.TrimPrefix(k,p);if _,exists:=s.Files[q];exists{return "",fmt.Errorf("destination exists")};v.Owner="operative";v.Group="operative";if v.Directory{v.Mode=0700}else{v.Mode=0600};v.Modified=s.TimeMS;nodes[q]=v}};for k,v:=range nodes{s.Files[k]=v}
  case "file.trash","file.move":
   if err:=writableParent(*s,p);err!=nil{return "",err};n,ok:=s.Files[p];if !ok||n.Owner!="operative"{return "",fmt.Errorf("not movable")};if s.CWD==p||strings.HasPrefix(s.CWD,p+"/"){return "",fmt.Errorf("working directory in use")}
   nodes:=map[string]Node{};for k,v:=range s.Files{if k==p||strings.HasPrefix(k,p+"/"){if v.Owner!="operative"{return "",fmt.Errorf("protected descendant")};nodes[k]=v}}
   if a.Kind=="file.trash"{if _,ok:=s.Trash[a.ID];ok{return "",fmt.Errorf("trash ID exists")};s.Trash[a.ID]=TrashEntry{p,nodes}}else{
    dest,err:=Resolve(s.CWD,a.Target);if err!=nil{return "",err};if dest==p||strings.HasPrefix(dest,p+"/"){return "",fmt.Errorf("invalid destination")};if err=writableParent(*s,dest);err!=nil{return "",err}
    for k:=range nodes{if _,exists:=s.Files[dest+strings.TrimPrefix(k,p)];exists{return "",fmt.Errorf("destination exists")}}
    for k,v:=range nodes{s.Files[dest+strings.TrimPrefix(k,p)]=v}
   };for k:=range nodes{delete(s.Files,k)}
  }
 case "trash.restore":
  t,ok:=s.Trash[a.Target];if !ok{return "",fmt.Errorf("trash entry missing")};if err:=writableParent(*s,t.Original);err!=nil{return "",err};for p:=range t.Nodes{if _,ok:=s.Files[p];ok{return "",fmt.Errorf("restore conflict")}};for p,n:=range t.Nodes{s.Files[p]=n};delete(s.Trash,a.Target)
 case "trash.purge":if t,ok:=s.Trash[a.Target];!ok||!a.Enabled||(s.System.VolumeLocked&&volumePath(t.Original)){return "",fmt.Errorf("purge requires confirmation")};delete(s.Trash,a.Target)
 default:return "",fmt.Errorf("unsupported action: %s",a.Kind)
 };return "",nil
}
func focus(s *State,w *Window){if s.Z==math.MaxUint64{ids:=make([]string,0,len(s.Windows));for id:=range s.Windows{ids=append(ids,id)};sort.Slice(ids,func(i,j int)bool{return s.Windows[ids[i]].Z<s.Windows[ids[j]].Z});for i,id:=range ids{v:=s.Windows[id];v.Z=uint64(i+1);s.Windows[id]=v};s.Z=uint64(len(ids))};s.Z++;w.Z=s.Z;s.Workspace=w.Workspace}

func advanceTime(s *State,delta int64) {
 s.TimeMS+=delta;missionTick(s,delta)
 sort.Slice(s.Scheduled,func(i,j int)bool{if s.Scheduled[i].Due==s.Scheduled[j].Due{return s.Scheduled[i].ID<s.Scheduled[j].ID};return s.Scheduled[i].Due<s.Scheduled[j].Due})
 for len(s.Scheduled)>0&&s.Scheduled[0].Due<=s.TimeMS{notice(s,s.Scheduled[0].Text);s.Scheduled=s.Scheduled[1:]};deliverWorld(s);dialogueTick(s)
}
