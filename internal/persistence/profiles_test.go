package persistence
import("testing";"os";"path/filepath";"encoding/json";"strings";"github.com/andreipath26/CYPHER/internal/engine")
func TestProfilesAndLock(t *testing.T){
 p:=NewProfiles(t.TempDir());release,e:=p.Acquire();if e!=nil{t.Fatal(e)};defer release();if _,e=p.Acquire();e==nil{t.Fatal("second instance accepted")}
 for _,id:=range []string{"../bad","CON","foo/bar","A",".."}{if _,_,e=p.Open(id);e==nil{t.Fatal(id)}}
 a,_,e:=p.Open("alpha");if e!=nil{t.Fatal(e)};b,_,e:=p.Open("beta");if e!=nil{t.Fatal(e)}
 for i,k:=range []string{"boot","login"}{if _,e=a.Dispatch(engine.Action{ID:k,Kind:k,Expected:uint64(i)});e!=nil{t.Fatal(e)}}
 if _,e=a.Dispatch(engine.Action{ID:"write",Kind:"file.write",Path:engine.Home+"/Documents/private",Text:"alpha",Expected:2});e!=nil{t.Fatal(e)}
 if _,ok:=b.Snapshot().Files[engine.Home+"/Documents/private"];ok{t.Fatal("cross profile leak")}
 a,_,e=p.Open("alpha");if e!=nil||a.Snapshot().Files[engine.Home+"/Documents/private"].Text!="alpha"{t.Fatal(e)}
}
func TestIntegrityAndStrictLegacy(t *testing.T){
 s:=engine.New("test");s.Version=1;s.System=engine.SystemState{};delete(s.Files,engine.Vault)
 raw,_:=json.Marshal(s);var v map[string]json.RawMessage;_ = json.Unmarshal(raw,&v);delete(v,"System");raw,_=json.Marshal(v)
 if m,e:=decode(raw);e!=nil||m.Version!=engine.Version{t.Fatal(e)}
 duplicate:=[]byte(strings.Replace(string(raw),"{","{\"Version\":1,",1));if _,e:=decode(duplicate);e==nil{t.Fatal("duplicate key accepted")}
 dir:=t.TempDir();st:=New(dir);if e:=st.Save(engine.New("test"));e!=nil{t.Fatal(e)}
 path:=filepath.Join(dir,"workstation.json");b,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};b=[]byte(strings.Replace(string(b),"Welcome.txt","Changed.txt",1));if _,e=decode(b);e==nil{t.Fatal("checksum mismatch accepted")}
}

func TestCaseSensitiveVirtualPathsSurviveSave(t *testing.T){
 s:=engine.New("test");s.Files[engine.Home+"/Documents/A"]=engine.Node{Owner:"operative",Mode:0600,Text:"upper"};s.Files[engine.Home+"/Documents/a"]=engine.Node{Owner:"operative",Mode:0600,Text:"lower"}
 st:=New(t.TempDir());if err:=st.Save(s);err!=nil{t.Fatal(err)};got,_,err:=st.Load("test");if err!=nil||got.Files[engine.Home+"/Documents/A"].Text!="upper"||got.Files[engine.Home+"/Documents/a"].Text!="lower"{t.Fatal(err)}
}
