// Package desktop is the restricted native webview bridge.
package desktop
import("embed";"fmt";"io/fs";"sync";"github.com/andreipath26/CYPHER/internal/engine")
//go:embed assets/*
var assets embed.FS
func Assets() fs.FS { f,err:=fs.Sub(assets,"assets");if err!=nil{panic(err)};return f }
type Bridge struct{ e *engine.Engine; ready func(); once sync.Once }
func New(e *engine.Engine,ready func())*Bridge{return &Bridge{e:e,ready:ready}}
func projection(s engine.State)engine.State{
 s.Receipts=nil;s.Clipboard="";s.Scheduled=nil
 for p,n:=range s.Files{if _,err:=engine.Read(s,p);err!=nil{delete(s.Files,p)}else{n.Text="";s.Files[p]=n}}
 for id,t:=range s.Trash{t.Nodes=nil;s.Trash[id]=t}
 if s.Session!="ACTIVE"{s.Investigation=nil;s.Files=nil;s.Trash=nil;s.Windows=nil;s.Notices=nil;s.Processes=nil;s.Packages=nil;s.CWD=""}
 return s
}
func(b *Bridge)Snapshot()engine.State{if b.ready!=nil{b.once.Do(b.ready)};return projection(b.e.Snapshot())}
func(b *Bridge)Dispatch(a engine.Action)(engine.Result,error){r,err:=b.e.Dispatch(a);if err!=nil{return engine.Result{},err};if r.State.Profile=="native-smoke"&&a.ID=="native-smoke-final"&&r.State.Session=="ACTIVE"&&r.State.Windows["files"].ID=="files"&&r.State.Files[engine.Home+"/Documents/native-smoke.txt"].Text=="native smoke"{for _,receipt:=range r.State.Receipts{if receipt.ID=="native-smoke-read"&&receipt.Output=="native smoke"{fmt.Println("CYPHER_NATIVE_SMOKE_OK");break}}};r.State=projection(r.State);return r,nil}
