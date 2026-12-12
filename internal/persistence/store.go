// Package persistence owns the only host filesystem boundary for workstation saves.
package persistence

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "runtime"
 "reflect"
 "strings"
 "sync"

 "github.com/andreipath26/CYPHER/internal/engine"
)
const MaxSave = 64 << 20
type Store struct { mu sync.Mutex; path string }
type envelope struct { Format int; SHA256 string; State json.RawMessage }
func New(dir string)*Store{return &Store{path:filepath.Join(dir,"workstation.json")}}
func strictJSON(b []byte,v any)error{
 // Reject duplicate object keys (exact keys), excessive depth and trailing data.
 d:=json.NewDecoder(bytes.NewReader(b));d.UseNumber()
 var visit func(int)error
 visit=func(depth int)error{
  if depth>64{return fmt.Errorf("JSON nesting limit")}
  tok,err:=d.Token();if err!=nil{return err}
  if tok==json.Delim('{'){seen:=map[string]bool{};for d.More(){key,err:=d.Token();if err!=nil{return err};k,ok:=key.(string);if !ok{return fmt.Errorf("invalid key")};if seen[k]{return fmt.Errorf("duplicate JSON key")};seen[k]=true;if err=visit(depth+1);err!=nil{return err}};_,err=d.Token();return err}
  if tok==json.Delim('['){for d.More(){if err=visit(depth+1);err!=nil{return err}};_,err=d.Token();return err}
  return nil
 }
 if err:=visit(0);err!=nil{return err};if _,err:=d.Token();err!=io.EOF{return fmt.Errorf("trailing data")}
 if err:=canonicalFields(b,reflect.TypeOf(v).Elem());err!=nil{return err};d=json.NewDecoder(bytes.NewReader(b));d.DisallowUnknownFields();return d.Decode(v)
}
func sum(b []byte)string{h:=sha256.Sum256(b);return hex.EncodeToString(h[:])}
func decode(b []byte)(engine.State,error){
 var s engine.State;if len(b)>MaxSave{return s,fmt.Errorf("save too large")}
 var shape map[string]json.RawMessage;if err:=json.Unmarshal(b,&shape);err!=nil{return s,err}
 if _,ok:=shape["Format"];ok{
  var e envelope;if err:=strictJSON(b,&e);err!=nil{return s,err};if e.Format!=2||sum(e.State)!=e.SHA256{return s,fmt.Errorf("save integrity or format mismatch")};if err:=strictJSON(e.State,&s);err!=nil{return s,err}
 }else{if err:=strictJSON(b,&s);err!=nil{return s,err};if s.Version!=1{return s,fmt.Errorf("legacy save version unsupported")}}
 return engine.Migrate(s)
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
 if err=f.Chmod(0600);err==nil{_,err=f.Write(b)};if err==nil{err=f.Sync()};ce:=f.Close();if err==nil{err=ce};if err!=nil{return err}
 if err=replaceFile(name,p);err!=nil{return err}
 // Best-effort directory sync after successful replacement; never report failure
 // after committing the rename, which would desynchronize in-memory state.
 if runtime.GOOS!="windows"{if dir,e:=os.Open(filepath.Dir(p));e==nil{_ = dir.Sync();_ = dir.Close()}}
 return nil
}
func(s *Store)Save(st engine.State)error{
 s.mu.Lock();defer s.mu.Unlock();if err:=engine.Validate(st);err!=nil{return err};raw,err:=json.Marshal(st);if err!=nil{return err};b,err:=json.Marshal(envelope{2,sum(raw),raw});if err!=nil{return err};if len(b)>MaxSave{return fmt.Errorf("save too large")}
 if err=os.MkdirAll(filepath.Dir(s.path),0700);err!=nil{return err}
 if old,e:=read(s.path);e==nil{if previous,de:=decode(old);de==nil{if previous.Profile!=st.Profile{return fmt.Errorf("profile mismatch")};if err=atomic(s.path+".bak",old);err!=nil{return err}}else{
  // Corrupt primary is preserved separately; never replace the validated backup.
  if err=atomic(s.path+".damaged",old);err!=nil{return err}
 }}else if !errors.Is(e,os.ErrNotExist){return e}
 return atomic(s.path,b)
}

// Require canonical struct-field spellings and required fields. Map keys remain
// case-sensitive virtual paths/IDs, unlike encoding/json's struct matching.
func canonicalFields(raw []byte,t reflect.Type)error{
 if t==reflect.TypeOf(json.RawMessage{}){return nil}
 if t.Kind()==reflect.Pointer{if bytes.Equal(bytes.TrimSpace(raw),[]byte("null")){return nil};return canonicalFields(raw,t.Elem())}
 switch t.Kind(){
 case reflect.Struct:
  var m map[string]json.RawMessage;if err:=json.Unmarshal(raw,&m);err!=nil||m==nil{return fmt.Errorf("expected %s object",t.Name())}
  legacy:=false;if t==reflect.TypeOf(engine.State{}){var v int;_ = json.Unmarshal(m["Version"],&v);legacy=v==1}
  for i:=0;i<t.NumField();i++{f:=t.Field(i);if !f.IsExported(){continue};parts:=strings.Split(f.Tag.Get("json"),",");name:=parts[0];if name=="-"{continue};if name==""{name=f.Name};optional:=false;for _,p:=range parts[1:]{if p=="omitempty"{optional=true}}
   if t==reflect.TypeOf(engine.State{})&&(name=="Investigation"||(legacy&&name=="System")){optional=true}
   v,ok:=m[name];if !ok{if optional{continue};return fmt.Errorf("missing required field %s.%s",t.Name(),name)};delete(m,name)
   if err:=canonicalFields(v,f.Type);err!=nil{return err}
  };if len(m)!=0{return fmt.Errorf("unknown or noncanonical field in %s",t.Name())}
 case reflect.Map:
  var m map[string]json.RawMessage;if err:=json.Unmarshal(raw,&m);err!=nil{return err};for _,v:=range m{if err:=canonicalFields(v,t.Elem());err!=nil{return err}}
 case reflect.Slice,reflect.Array:
  var a []json.RawMessage;if err:=json.Unmarshal(raw,&a);err!=nil{return err};for _,v:=range a{if err:=canonicalFields(v,t.Elem());err!=nil{return err}}
 default:if bytes.Equal(bytes.TrimSpace(raw),[]byte("null")){return fmt.Errorf("unexpected null %s",t.Kind())}
 }
 return nil
}
