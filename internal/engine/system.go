package engine

import (
 "fmt"
 "strings"
 "sort"
)

const Vault = Home+"/Vault"
type Extension struct { ID, Version, Digest, Namespace, Kind string; Capabilities []string }
type SystemState struct {
 Edition string
 VolumeLocked bool
 Extensions map[string]Extension
 Log []SystemEvent
}
type SystemEvent struct { Revision uint64; TimeMS int64; Kind string }
type ResourceUsage struct { Nodes, Bytes, CapacityBytes, MemoryMB, CapacityMB, Processes, Windows int }

func initSystem(s *State){
 s.System=SystemState{Edition:"stock",VolumeLocked:true,Extensions:map[string]Extension{}}
 s.Files[Vault]=Node{Directory:true,Owner:"operative",Mode:0700}
}
func Migrate(s State)(State,error){
 if s.Files==nil{return State{},fmt.Errorf("missing virtual filesystem")}
 if s.Version==1{
  if s.System.Edition!=""{return State{},fmt.Errorf("unexpected legacy system state")}
  // Preserve any pre-existing user Vault rather than silently overwrite it.
  if n,ok:=s.Files[Vault];ok&&!n.Directory{return State{},fmt.Errorf("legacy Vault conflicts with new volume")}
  existing:=s.Files[Vault]
  initSystem(&s)
  if existing.Directory{s.Files[Vault]=existing};if volumePath(s.CWD){s.CWD=Home}
  s.Version=Version
 }
 if s.Files!=nil{for p,n:=range identityFiles(){if _,ok:=s.Files[p];!ok{s.Files[p]=n}}};if s.Apps==nil{initApps(&s);seedPhoto(&s)};ensureMarlowe(&s);ensureWorld(&s);return s,Validate(s)
}
func IsProfileID(id string)bool{
 if !validID(id)||len(id)>32||strings.Contains(id,".")||id!=strings.ToLower(id){return false}
 switch strings.ToUpper(id){case "CON","PRN","AUX","NUL","COM1","COM2","COM3","COM4","COM5","COM6","COM7","COM8","COM9","LPT1","LPT2","LPT3","LPT4","LPT5","LPT6","LPT7","LPT8","LPT9":return false}
 return true
}
func volumePath(p string)bool{return p==Vault||strings.HasPrefix(p,Vault+"/")}
func volumeAccess(s State,p string)error{if s.System.VolumeLocked&&volumePath(p){return fmt.Errorf("virtual volume locked")};return nil}
func validateSystem(s State)error{
 x:=s.System
 if x.Edition!="stock"||x.Extensions==nil||len(x.Extensions)>64||len(x.Log)>128||!s.Files[Vault].Directory{return fmt.Errorf("invalid system state")}
 for id,p:=range x.Extensions{if id!=p.ID||!validExtension(p){return fmt.Errorf("invalid extension registry")}}
 for _,p:=range s.Packages{if _,ok:=x.Extensions[p.ID];!ok{return fmt.Errorf("unregistered package")}}
 for id,p:=range x.Extensions{q,ok:=s.Packages[id];if !ok||q.ID!=id||q.Version!=p.Version||q.Digest!=p.Digest{return fmt.Errorf("package pin mismatch")}}
 var prev uint64
 for _,e:=range x.Log{if e.Revision<=prev||e.Revision>s.Revision||e.TimeMS<0||e.TimeMS>s.TimeMS||len(e.Kind)>64{return fmt.Errorf("invalid system log")};prev=e.Revision}
 return nil
}
func recordSystem(s *State,kind string){
 if kind=="tick"||kind=="clipboard.get"||kind=="system.resources"{return}
 s.System.Log=append(s.System.Log,SystemEvent{s.Revision,s.TimeMS,kind})
 if len(s.System.Log)>128{s.System.Log=s.System.Log[len(s.System.Log)-128:]}
}
func Resources(s State)ResourceUsage{
 r:=ResourceUsage{Nodes:len(s.Files),Bytes:totalBytes(s),CapacityBytes:MaxBytes,CapacityMB:512,Windows:len(s.Windows)}
 for _,p:=range s.Processes{if p.Running{r.Processes++;r.MemoryMB+=p.MemoryMB}}
 if s.Session=="ACTIVE"||s.Session=="LOCKED"{r.Processes+=len(s.Windows);r.MemoryMB+=len(s.Windows)*12}
 for _,t:=range s.Trash{r.Nodes+=len(t.Nodes)}
 return r
}
// Only engine-authored declarative descriptors can be activated by this registry.
// External archive parsing, dependency resolution and creator content are G03/E04.
var builtinExtensions=map[string]Extension{
 "cypher.contrast":{ID:"cypher.contrast",Version:"1.0.0",Digest:caseDigest([]byte("cypher.contrast:1.0.0:theme")),Namespace:"cypher.contrast",Kind:"theme",Capabilities:[]string{"theme"}},
}
func validExtension(p Extension)bool{
 q,ok:=builtinExtensions[p.ID];if !ok||p.Version!=q.Version||p.Digest!=q.Digest||p.Namespace!=q.Namespace||p.Kind!=q.Kind||len(p.Capabilities)!=len(q.Capabilities){return false};for i,v:=range p.Capabilities{if v!=q.Capabilities[i]{return false}};return true
}
func extensionAction(s *State,a Action)(string,error){
 switch a.Kind{
 case "extension.list":
  keys:=[]string{};for k:=range builtinExtensions{keys=append(keys,k)};sort.Strings(keys);var out strings.Builder
  for _,k:=range keys{p:=builtinExtensions[k];status:="available";if _,ok:=s.System.Extensions[k];ok{status="pinned"};fmt.Fprintf(&out,"%s %s [%s]\n",k,p.Version,status)};return out.String(),nil
 case "extension.pin":
  if !a.Enabled{return "",fmt.Errorf("explicit consent required")};p,ok:=builtinExtensions[a.Target];if !ok{return "",fmt.Errorf("unknown extension")};s.System.Extensions[p.ID]=p;s.Packages[p.ID]=Package{p.ID,p.Version,p.Digest};return "Extension pinned to profile.",nil
 case "extension.unpin":
  if !a.Enabled{return "",fmt.Errorf("explicit consent required")};if _,ok:=s.System.Extensions[a.Target];!ok{return "",fmt.Errorf("extension not pinned")};delete(s.System.Extensions,a.Target);delete(s.Packages,a.Target);return "Extension unpinned.",nil
 }
 return "",fmt.Errorf("invalid extension action")
}

func redactVolumeReceipts(s *State){
 // Output can contain an arbitrary copied excerpt, not just file.read.
 // Preserve idempotency IDs/digests, redact retained output conservatively.
 for i:=range s.Receipts{s.Receipts[i].Output=""}
 s.Clipboard=""
}

func identityFiles()map[string]Node{return map[string]Node{
 "/etc/passwd":{Owner:"root",Mode:0444,Text:"root:x:0:0:Virtual system:/root:/bin/false\noperative:x:1000:1000:Operative:/home/operative:/bin/cypher\n"},
 "/etc/group":{Owner:"root",Mode:0444,Text:"root:x:0:\noperative:x:1000:operative\nbureau:x:1001:operative\n"},
}}
