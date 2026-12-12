package persistence

import (
 "fmt"
 "os"
 "path/filepath"
 "sort"
 "sync"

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
 if _,statErr:=os.Stat(filepath.Join(dir,"workstation.json"));os.IsNotExist(statErr)&&!recovered{if e=st.Save(s);e!=nil{return nil,false,e}}
 en,e:=engine.Open(s,st.Save);return en,recovered,e
}
// The OS releases this advisory lock when the process exits, including crashes.
// Keep the lock file rather than unlinking a potentially locked inode.
func(p *Profiles)Acquire()(func(),error){
 if e:=os.MkdirAll(p.root,0700);e!=nil{return nil,e}
 f,e:=os.OpenFile(filepath.Join(p.root,"instance.v2.lock"),os.O_CREATE|os.O_RDWR,0600);if e!=nil{return nil,e}
 if e=lockFile(f);e!=nil{_ = f.Close();return nil,fmt.Errorf("another CYPHER instance owns the profile directory: %w",e)}
 var once sync.Once
 return func(){once.Do(func(){_ = unlockFile(f);_ = f.Close()})},nil
}
