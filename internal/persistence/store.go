// Package persistence owns the only host filesystem boundary for workstation saves.
package persistence

import (
 "bytes"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "sync"

 "github.com/andreipath26/CYPHER/internal/engine"
)
const MaxSave = 64 << 20
type Store struct { mu sync.Mutex; path string }
func New(dir string)*Store{return &Store{path:filepath.Join(dir,"workstation.json")}}
func decode(b []byte)(engine.State,error){
 var s engine.State;if len(b)>MaxSave{return s,fmt.Errorf("save too large")};d:=json.NewDecoder(bytes.NewReader(b));d.DisallowUnknownFields();if err:=d.Decode(&s);err!=nil{return s,err};if err:=d.Decode(new(any));err!=io.EOF{return s,fmt.Errorf("trailing data")};return s,engine.Validate(s)
}
func read(p string)([]byte,error){f,err:=os.Open(p);if err!=nil{return nil,err};defer f.Close();b,err:=io.ReadAll(io.LimitReader(f,MaxSave+1));if len(b)>MaxSave{return nil,fmt.Errorf("save too large")};return b,err}
func(s *Store)Load(profile string)(engine.State,bool,error){
 s.mu.Lock();defer s.mu.Unlock()
 b,err:=read(s.path);if err==nil{if st,e:=decode(b);e==nil{if st.Profile!=profile{return engine.State{},false,fmt.Errorf("profile mismatch")};return st,false,nil}}
 backup,be:=read(s.path+".bak");if be==nil{if st,e:=decode(backup);e==nil&&st.Profile==profile{return st,true,nil}}
 if errors.Is(err,os.ErrNotExist)&&errors.Is(be,os.ErrNotExist){return engine.New(profile),false,nil}
 return engine.State{},false,fmt.Errorf("no valid save; originals preserved")
}
func atomic(p string,b []byte)error{
 f,err:=os.CreateTemp(filepath.Dir(p),".cypher-");if err!=nil{return err};name:=f.Name();defer os.Remove(name)
 if err=f.Chmod(0600);err==nil{_,err=f.Write(b)};if err==nil{err=f.Sync()};ce:=f.Close();if err==nil{err=ce};if err!=nil{return err};return os.Rename(name,p)
}
func(s *Store)Save(st engine.State)error{
 s.mu.Lock();defer s.mu.Unlock();if err:=engine.Validate(st);err!=nil{return err};b,err:=json.Marshal(st);if err!=nil{return err};if len(b)>MaxSave{return fmt.Errorf("save too large")}
 if err=os.MkdirAll(filepath.Dir(s.path),0700);err!=nil{return err}
 if old,e:=read(s.path);e==nil{if previous,de:=decode(old);de==nil{if previous.Profile!=st.Profile{return fmt.Errorf("profile mismatch")};if err=atomic(s.path+".bak",old);err!=nil{return err}}}
 return atomic(s.path,b)
}
