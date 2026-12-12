package persistence

import (
 "fmt"
 "os"
 "path/filepath"
 "sort"

 "github.com/andreipath26/CYPHER/internal/engine"
)

// Profile manager only accepts a constrained ID, never a path from game content.
type Profiles struct { root string }
func NewProfiles(root string)*Profiles{return &Profiles{root:root}}
func(p *Profiles)List()([]string,error){
 entries,e:=os.ReadDir(p.root);if os.IsNotExist(e){return []string{},nil};if e!=nil{return nil,e}
 out:=[]string{};for _,v:=range entries{if v.IsDir()&&engine.IsProfileID(v.Name()){out=append(out,v.Name())}}
 sort.Strings(out);return out,nil
}
func(p *Profiles)Open(id string)(*engine.Engine,bool,error){
 if !engine.IsProfileID(id){return nil,false,fmt.Errorf("invalid profile ID")}
 dir:=filepath.Join(p.root,id)
 if info,e:=os.Lstat(dir);e==nil{if !info.IsDir()||info.Mode()&os.ModeSymlink!=0{return nil,false,fmt.Errorf("invalid profile directory")}}else if !os.IsNotExist(e){return nil,false,e}
 st:=New(dir);s,recovered,e:=st.Load(id);if e!=nil{return nil,false,e}
 if _,statErr:=os.Stat(dir);os.IsNotExist(statErr){if e=st.Save(s);e!=nil{return nil,false,e}}
 en,e:=engine.Open(s,st.Save);return en,recovered,e
}
// A single native instance owns the profile directory. Crash recovery is explicit:
// after verifying no CYPHER process is running, remove the empty instance.lock directory.
func(p *Profiles)Acquire()(func(),error){
 if e:=os.MkdirAll(p.root,0700);e!=nil{return nil,e};lock:=filepath.Join(p.root,"instance.lock")
 if e:=os.Mkdir(lock,0700);e!=nil{return nil,fmt.Errorf("profile directory in use or stale instance.lock: %w",e)}
 return func(){_ = os.Remove(lock)},nil
}
