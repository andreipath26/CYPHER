// Package desktop is the restricted native webview bridge.
package desktop
import("embed";"strings";"fmt";"io/fs";"sync";"github.com/andreipath26/CYPHER/internal/engine")
//go:embed assets/*
var assets embed.FS
func Assets() fs.FS { f,err:=fs.Sub(assets,"assets");if err!=nil{panic(err)};return f }
type ProfileProvider interface { List()([]string,error); Open(string)(*engine.Engine,bool,error) }
type Bridge struct{ mu sync.Mutex; e *engine.Engine; ready func(); once sync.Once; profiles ProfileProvider; recovery string; recoveryOnly bool; generator Generator; job *dialogueJob }
func New(e *engine.Engine,ready func())*Bridge{return &Bridge{e:e,ready:ready}}
func projection(s engine.State)engine.State{
 if s.World!=nil{s.World.Attachments=nil;for i:=range s.World.Events{if s.World.Events[i].Kind=="reply"{s.World.Events[i].Text=""}}};if s.Marlowe!=nil{s.Marlowe.Segments=nil};s.Receipts=nil;s.Clipboard="";s.Scheduled=nil;for i:=range s.CaseArchive{s.CaseArchive[i].Artifacts=nil;s.CaseArchive[i].Seals=nil}
 for p,n:=range s.Files{if _,err:=engine.Read(s,p);err!=nil{delete(s.Files,p)}else{n.Text="";s.Files[p]=n}}
 for id,t:=range s.Trash{if s.System.VolumeLocked&&(t.Original==engine.Vault||strings.HasPrefix(t.Original,engine.Vault+"/")){delete(s.Trash,id);continue};t.Nodes=nil;s.Trash[id]=t}
 if s.Session!="ACTIVE"{s.Apps=nil;s.Marlowe=nil;s.World=nil;s.Addons=nil;s.System.Log=nil;s.System.Extensions=nil;s.Investigation=nil;s.Mission=nil;s.CaseArchive=nil;s.Files=nil;s.Trash=nil;s.Windows=nil;s.Notices=nil;s.Processes=nil;s.Packages=nil;s.CWD=""}
 return s
}
func(b *Bridge)Snapshot()engine.State{b.mu.Lock();defer b.mu.Unlock();if b.ready!=nil{b.once.Do(b.ready)};return projection(b.e.Snapshot())}
func(b *Bridge)Dispatch(a engine.Action)(engine.Result,error){b.mu.Lock();defer b.mu.Unlock();if b.recoveryOnly{return engine.Result{},fmt.Errorf("select a valid profile first")};r,err:=b.e.Dispatch(a);if err!=nil{return engine.Result{},err};if r.State.Profile=="native-smoke"{fmt.Printf("CYPHER_NATIVE_SMOKE_ACTION id=%s kind=%s revision=%d\n",a.ID,a.Kind,r.State.Revision)};if r.State.Session!="ACTIVE"||a.Kind=="marlowe.clear"||a.Kind=="marlowe.forget"{b.cancelDialogue()};if r.State.Profile=="native-smoke"&&a.ID=="native-smoke-final"&&r.State.Session=="ACTIVE"&&r.State.Windows["files"].ID=="files"&&r.State.Files[engine.Home+"/Documents/native-smoke.txt"].Text=="native smoke"{for _,receipt:=range r.State.Receipts{if receipt.ID=="native-smoke-read"&&receipt.Output=="native smoke"{fmt.Println("CYPHER_NATIVE_SMOKE_OK");break}}};if r.State.Profile=="native-smoke"&&a.ID=="native-smoke-ui"&&r.State.Session=="ACTIVE"&&r.State.Workspace==0&&r.State.Windows["files"].Restore==nil{if r.State.Apps!=nil&&r.State.Apps.Draft.Subject=="Native test"&&len(r.State.Apps.Chat)==1&&r.State.Addons!=nil&&len(r.State.Addons.Installed)==0{fmt.Println("CYPHER_NATIVE_G03_SMOKE_OK")};fmt.Println("CYPHER_NATIVE_UI_SMOKE_OK")};if r.State.Profile=="native-smoke"&&a.ID=="native-smoke-g04"&&r.State.Investigation!=nil&&r.State.Investigation.Submitted!=""&&len(r.State.Investigation.Seals)==2&&r.State.Investigation.Proof!=""&&len(r.State.Investigation.Markers)==1{fmt.Println("CYPHER_NATIVE_G04_SMOKE_OK")};if r.State.Profile=="native-smoke"&&a.ID=="native-smoke-g05"&&r.State.Marlowe!=nil&&r.State.World!=nil&&r.State.Marlowe.Memories["music"].Value=="jazz"&&r.State.World.Balance==950&&len(r.State.World.Contacts["vance"].Messages)>0&&len(r.State.World.Contacts["shaw"].Messages)>0&&len(r.State.World.News)==2{fmt.Println("CYPHER_NATIVE_G05_SMOKE_OK")};if r.State.Profile=="native-smoke"&&a.ID=="native-smoke-g06"{outcome:="<nil>";if r.State.Mission!=nil{outcome=r.State.Mission.Outcome};seals:=-1;if r.State.Investigation!=nil{seals=len(r.State.Investigation.Seals)};fmt.Printf("CYPHER_NATIVE_G06_STATE outcome=%s seals=%d\n",outcome,seals);if outcome=="handed-real"&&seals==2{fmt.Println("CYPHER_NATIVE_G06_SMOKE_OK")}};if r.State.Profile=="native-dialogue-smoke"&&a.ID=="native-hybrid-verified"&&r.State.Marlowe!=nil&&r.State.Marlowe.Generated>0&&r.State.Files[engine.Home+"/Documents/hybrid-smoke.txt"].Text=="responsive"&&r.State.Investigation==nil{fmt.Println("CYPHER_NATIVE_HYBRID_SMOKE_OK")};r.State=projection(r.State);return r,nil}

func NewWithProfiles(e *engine.Engine,ready func(),p ProfileProvider)*Bridge{b:=New(e,ready);b.profiles=p;return b}
func(b *Bridge)Profiles()([]string,error){b.mu.Lock();defer b.mu.Unlock();if b.profiles==nil{return []string{},nil};return b.profiles.List()}
func(b *Bridge)SwitchProfile(id string)(engine.State,error){
 b.mu.Lock();defer b.mu.Unlock()
 if b.profiles==nil{return engine.State{},fmt.Errorf("profiles unavailable")}
 old:=b.e.Snapshot();if old.Session!="OFF"&&old.Session!="LOGIN"{return engine.State{},fmt.Errorf("log out before switching profiles")}
 e,recovered,err:=b.profiles.Open(id);if err!=nil{return engine.State{},err};s:=e.Snapshot()
 // Re-enter login rather than exposing the previous profile's unlocked desktop.
 if s.Session=="ACTIVE"||s.Session=="LOCKED"{r,err:=e.Dispatch(engine.Action{ID:fmt.Sprintf("profile-switch-%d",s.Revision),Expected:s.Revision,Kind:"restart"});if err!=nil{return engine.State{},err};s=r.State}
 b.cancelDialogue();b.e=e;b.recoveryOnly=false;b.recovery="";if recovered{b.recovery="Previous valid save recovered; damaged original preserved."};return projection(s),nil
}

func NewRecovery(p ProfileProvider,message string)*Bridge{
 e,_:=engine.Open(engine.New("recovery"),nil);b:=NewWithProfiles(e,nil,p);b.recoveryOnly=true;b.recovery=message;return b
}
func(b *Bridge)RecoveryStatus()string{b.mu.Lock();defer b.mu.Unlock();return b.recovery}
func NewRecovered(e *engine.Engine,ready func(),p ProfileProvider)*Bridge{b:=NewWithProfiles(e,ready,p);b.recovery="Previous valid save recovered; damaged original preserved.";return b}

func(b *Bridge)RecoveryRequired()bool{b.mu.Lock();defer b.mu.Unlock();return b.recoveryOnly}

func(b *Bridge)TerminalDialogueText(line string)(string,error){return engine.TerminalDialogueText(line)}
