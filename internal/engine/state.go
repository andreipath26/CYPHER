// Package engine implements the authoritative, offline virtual workstation.
package engine

import (
 "encoding/json"
 "fmt"
 "path"
 "sort"
 "strings"
 "unicode/utf8"
)

const Version = 2
const MaxFile = 256 << 10
const MaxNodes = 4096
const MaxBytes = 8 << 20
const Home = "/home/operative"

type Node struct {
 Directory bool `json:"directory"`
 Owner string `json:"owner"`
 Group string `json:"group,omitempty"`
 Mode uint32 `json:"mode"`
 Text string `json:"text,omitempty"`
 Modified int64 `json:"modified"`
}
type Rect struct { X int; Y int; Width int; Height int }
type Window struct {
 ID string
 Workspace int
 Z uint64
 Rect Rect
 Restore *Rect
 Minimized bool
}
type Process struct { ID string; Name string; Running bool; MemoryMB int }
type Notice struct { Sequence uint64; Text string }
type Scheduled struct { ID string; Due int64; Text string }
type Package struct { ID string; Version string; Digest string }
type TrashEntry struct { Original string; Nodes map[string]Node }
type Receipt struct { ID string; Digest string; Revision uint64; Output string }
type Settings struct { Theme string; Wallpaper string; Sound bool; FontSize int; Language string `json:",omitempty"`; Audio *AudioSettings `json:",omitempty"` }
type State struct {
 Version int
 Profile string
 Revision uint64
 Session string
 TimeMS int64
 Workspace int
 Z uint64
 Windows map[string]Window
 Files map[string]Node
 Trash map[string]TrashEntry
 Processes map[string]Process
 Notices []Notice
 Scheduled []Scheduled
 Packages map[string]Package
 Settings Settings
 Clipboard string
 CWD string
 Receipts []Receipt
 Mission *MissionState `json:",omitempty"`
	Campaign *CampaignState `json:",omitempty"`
 Investigation *Investigation
 CaseArchive []ArchivedCase `json:",omitempty"`
 System SystemState
 Apps *AppState `json:"Apps,omitempty"`
 Marlowe *MarloweState `json:",omitempty"`
 World *WorldState `json:",omitempty"`
 Addons *AddonState `json:"Addons,omitempty"`
}

var apps = map[string]bool{"files":true,"editor":true,"terminal":true,"settings":true,"monitor":true,"about":true,"analysis":true,"whaxon":true,"photo":true,"mail":true,"browser":true,"software":true,"document":true,"messenger":true,"operations":true}
func Apps() []string { a:=make([]string,0,len(apps)); for id:=range apps { a=append(a,id) }; sort.Strings(a); return a }

func New(profile string) State {
 s:=State{Version:Version,Profile:profile,Session:"OFF",Windows:map[string]Window{},Files:map[string]Node{},Trash:map[string]TrashEntry{},Processes:map[string]Process{},Packages:map[string]Package{},Settings:Settings{Theme:"stock",Wallpaper:"night",Sound:true,FontSize:14,Language:"en"},CWD:Home}
 for _,p:=range []string{"/","/bin","/boot","/dev","/etc","/home","/opt","/opt/whaxon","/opt/bureau","/proc","/root","/tmp","/usr","/var","/var/log","/var/cache"} { s.Files[p]=Node{Directory:true,Owner:"root",Mode:0755} }
 s.Files["/root"]=Node{Directory:true,Owner:"root",Mode:0700}
 s.Files["/tmp"]=Node{Directory:true,Owner:"operative",Mode:0755}
 for _,p:=range []string{"","/Desktop","/Documents","/Downloads","/Contracts","/Evidence","/Tools","/Inbox","/Archive","/Development","/Personal","/Music","/.config","/.local","/.local/share","/.local/share/cypher","/.local/share/cypher/comms"} { s.Files[Home+p]=Node{Directory:true,Owner:"operative",Mode:0700} }
 s.Files[Home+"/Documents/Welcome.txt"]=Node{Owner:"operative",Mode:0600,Text:"CYPHER OS\nVirtual workstation online. All files and commands are simulated.\n"}
 s.Files[Home+"/Documents/Notes.txt"]=Node{Owner:"operative",Mode:0600,Text:""}
 for p,n:=range identityFiles(){s.Files[p]=n}
 s.Files["/etc/os-release"]=Node{Owner:"root",Mode:0644,Text:"NAME=CYPHER OS\nVERSION=development\n"}
 s.Processes["init"]=Process{"init","Virtual init",false,16}
 s.Processes["desktop"]=Process{"desktop","Desktop session",false,32}
 initSystem(&s)
 initApps(&s);seedPhoto(&s);ensureMarlowe(&s);ensureWorld(&s)
 return s
}
func Clone(s State) State { b,_:=json.Marshal(s); var c State; _=json.Unmarshal(b,&c); return c }
func validID(s string) bool { if len(s)==0||len(s)>128{return false}; for _,r:=range s {if !(r>='a'&&r<='z'||r>='A'&&r<='Z'||r>='0'&&r<='9'||r=='-'||r=='_'||r=='.'){return false}};return s!="."&&s!=".." }
func Resolve(cwd,p string)(string,error){
 if p==""||len(p)>1024||!utf8.ValidString(p)||strings.ContainsAny(p,"\\\x00\r\n"){return "",fmt.Errorf("invalid virtual path")}
 for _,r:=range p {if r<32||r==127{return "",fmt.Errorf("invalid virtual path")}}
 if p=="~"{p=Home}else if strings.HasPrefix(p,"~/"){p=Home+p[1:]}
 if !strings.HasPrefix(p,"/"){p=path.Join(cwd,p)}
 return path.Clean(p),nil
}
func nodeGroup(n Node)string{if n.Group!=""{return n.Group};return n.Owner}
func access(n Node,bit uint32)bool { if n.Owner=="operative"{return n.Mode&(bit<<6)!=0};g:=nodeGroup(n);if g=="bureau"||g=="operative"{return n.Mode&(bit<<3)!=0};return n.Mode&bit!=0 }
func traverse(s State,p string)error{
 if err:=volumeAccess(s,p);err!=nil{return err}
 for q:=path.Dir(p);;q=path.Dir(q){n,ok:=s.Files[q];if !ok||!n.Directory||!access(n,1){return fmt.Errorf("directory inaccessible: %s",q)};if q=="/"{break}}
 return nil
}
func Read(s State,p string)(Node,error){
 if !casePathAllowed(s,p){return Node{},fmt.Errorf("outside selected investigation scope")};if !operationPathAllowed(s,p){return Node{},fmt.Errorf("record not retrieved; use the fictional relay first")};if err:=volumeAccess(s,p);err!=nil{return Node{},err};if err:=traverse(s,p);err!=nil{return Node{},err}; n,ok:=s.Files[p];if !ok||!access(n,4){return Node{},fmt.Errorf("file inaccessible: %s",p)};return n,nil
}
func List(s State,p string)([]string,error){
 n,err:=Read(s,p);if err!=nil||!n.Directory||!access(n,1){return nil,fmt.Errorf("directory inaccessible: %s",p)}
 out:=[]string{};for k:=range s.Files{if k!=p&&path.Dir(k)==p&&casePathAllowed(s,k)&&operationPathAllowed(s,k){out=append(out,path.Base(k))}};sort.Strings(out);return out,nil
}
func mutable(p string)bool{return strings.HasPrefix(p,Home+"/")||strings.HasPrefix(p,"/tmp/")}
func writableParent(s State,p string)error{if !mutable(p)||p==Vault{return fmt.Errorf("protected path")};if err:=traverse(s,p);err!=nil{return err};n:=s.Files[path.Dir(p)];if !access(n,2){return fmt.Errorf("permission denied")};return nil}
func receiptBytes(rs []Receipt)int{n:=0;for _,r:=range rs{n+=len(r.Output)};return n}
func totalBytes(s State)int{n:=0;for _,v:=range s.Files{n+=len(v.Text)};for _,e:=range s.Trash{for _,v:=range e.Nodes{n+=len(v.Text)}};return n}
func Validate(s State)error{
 if s.Version!=Version||!validID(s.Profile)||s.TimeMS<0||s.Workspace<0||s.Workspace>3{return fmt.Errorf("invalid state header")}
 switch s.Session{case "OFF","LOGIN","ACTIVE","LOCKED":default:return fmt.Errorf("invalid session")}
 if s.Files==nil||s.Windows==nil||s.Processes==nil||s.Trash==nil||s.Packages==nil{return fmt.Errorf("missing state maps")}
 if len(s.Files)>MaxNodes||len(s.Trash)>128||len(s.Receipts)>256||receiptBytes(s.Receipts)>2<<20||len(s.Notices)>128||len(s.Scheduled)>128||totalBytes(s)>MaxBytes{return fmt.Errorf("state limit exceeded")}
 if e:=validateAudio(s);e!=nil{return e};if s.Settings.FontSize<10||s.Settings.FontSize>24||(s.Settings.Theme!="stock"&&s.Settings.Theme!="contrast")||(s.Settings.Wallpaper!="night"&&s.Settings.Wallpaper!="plain")||!validLanguagePreference(s.Settings.Language)||len(s.Clipboard)>MaxFile{return fmt.Errorf("invalid settings")}
 checkNode:=func(p string,n Node)error{q,err:=Resolve("/",p);if err!=nil||q!=p||!strings.HasPrefix(p,"/")||n.Mode>0777||(n.Owner!="root"&&n.Owner!="operative")||(nodeGroup(n)!="root"&&nodeGroup(n)!="operative"&&nodeGroup(n)!="bureau")||len(n.Text)>MaxFile||!utf8.ValidString(n.Text)||(n.Directory&&n.Text!="")||n.Modified<0||n.Modified>s.TimeMS{return fmt.Errorf("invalid node %s",p)};return nil}
 for p,n:=range s.Files{if err:=checkNode(p,n);err!=nil{return err};if p!="/"{if parent,ok:=s.Files[path.Dir(p)];!ok||!parent.Directory{return fmt.Errorf("missing parent %s",p)}}}
 for _,p:=range []string{"/",Home,"/tmp","/etc","/home","/root"}{if !s.Files[p].Directory{return fmt.Errorf("missing required directory %s",p)}}
 if n,err:=Read(s,s.CWD);err!=nil||!n.Directory||!access(n,1){return fmt.Errorf("invalid working directory")}
 count:=len(s.Files);for id,e:=range s.Trash{if !validID(id)||!mutable(e.Original)||len(e.Nodes)==0{return fmt.Errorf("invalid trash entry")};if _,ok:=e.Nodes[e.Original];!ok{return fmt.Errorf("missing trash root")};for p,n:=range e.Nodes{count++;if (p!=e.Original&&!strings.HasPrefix(p,e.Original+"/"))||checkNode(p,n)!=nil{return fmt.Errorf("invalid trash node")};if p!=e.Original&&!e.Nodes[path.Dir(p)].Directory{return fmt.Errorf("invalid trash parent")}}};if count>MaxNodes{return fmt.Errorf("node limit")}
 zs:=map[uint64]bool{};for id,w:=range s.Windows{if !apps[id]||w.ID!=id||w.Workspace<0||w.Workspace>3||!validRect(w.Rect)||w.Z==0||w.Z>s.Z||zs[w.Z]||(w.Restore!=nil&&!validRect(*w.Restore)){return fmt.Errorf("invalid window")};zs[w.Z]=true}
 if len(s.Processes)!=2{return fmt.Errorf("invalid services")};for _,id:=range []string{"init","desktop"}{p,ok:=s.Processes[id];if !ok||p.ID!=id||p.MemoryMB<0||p.MemoryMB>1024{return fmt.Errorf("invalid process")}}
 seen:=map[string]bool{};for _,r:=range s.Receipts{if !validID(r.ID)||seen[r.ID]||r.Revision>s.Revision||len(r.Digest)!=64||len(r.Output)>MaxFile{return fmt.Errorf("invalid receipt")};seen[r.ID]=true}
 seen=map[string]bool{};for _,e:=range s.Scheduled{if !validID(e.ID)||seen[e.ID]||e.Due<s.TimeMS||len(e.Text)>1024{return fmt.Errorf("invalid event")};seen[e.ID]=true}
 for id,p:=range s.Packages{if !validID(id)||p.ID!=id||len(p.Version)>64||len(p.Digest)!=64{return fmt.Errorf("invalid package")}}
 if err:=validateSystem(s);err!=nil{return err};if err:=validateAddons(s);err!=nil{return err};if err:=validateApps(s);err!=nil{return err};if err:=validateMarlowe(s);err!=nil{return err};if err:=validateWorld(s);err!=nil{return err};if err:=validateArchive(s);err!=nil{return err};if err:=validateMission(s);err!=nil{return err};if err:=validateCampaign(s);err!=nil{return err};if err:=validateOperations(s);err!=nil{return err};return validateInvestigation(s)
}
func validLanguagePreference(language string) bool {
	return language == "" || supportedLanguage(language)
}

func supportedLanguage(language string) bool {
	switch language {
	case "en", "zh-CN", "ru", "es", "pt-BR", "de", "fr", "ja", "ko":
		return true
	default:
		return false
	}
}

func effectiveLanguagePreference(settings Settings) string {
	if settings.Language == "" {
		return "en"
	}
	return settings.Language
}
func validRect(r Rect)bool{return r.X>=0&&r.Y>=0&&r.X<=8192&&r.Y<=8192&&r.Width>=240&&r.Height>=140&&r.Width<=8192&&r.Height<=8192}
