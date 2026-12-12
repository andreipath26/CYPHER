package desktop
import("testing";"github.com/andreipath26/CYPHER/internal/persistence";"github.com/andreipath26/CYPHER/internal/engine")
func TestProjection(t *testing.T){s:=engine.New("test");s.Session="ACTIVE";s.Files["/root/secret"]=engine.Node{Owner:"root",Mode:0600,Text:"hidden"};e,err:=engine.Open(s,nil);if err!=nil{t.Fatal(err)};b:=New(e,nil);v:=b.Snapshot();if _,ok:=v.Files["/root/secret"];ok{t.Fatal("hidden file disclosed")};if v.Files[engine.Home+"/Documents/Welcome.txt"].Text!=""{t.Fatal("unread text exposed")};r,err:=b.Dispatch(engine.Action{ID:"read",Kind:"file.read",Path:"~/Documents/Welcome.txt"});if err!=nil||r.Output==""{t.Fatal(err)};_,err=b.Dispatch(engine.Action{ID:"lock",Expected:1,Kind:"lock"});if err!=nil||b.Snapshot().Files!=nil{t.Fatal("locked data visible")}}

func TestProfileSwitchIsolation(t *testing.T){
 p:=persistence.NewProfiles(t.TempDir());a,_,err:=p.Open("alpha");if err!=nil{t.Fatal(err)}
 b:=NewWithProfiles(a,nil,p)
 for i,k:=range []string{"boot","login"}{if _,err=b.Dispatch(engine.Action{ID:k,Kind:k,Expected:uint64(i)});err!=nil{t.Fatal(err)}}
 if _,err=b.Dispatch(engine.Action{ID:"create",Expected:2,Kind:"file.write",Path:engine.Home+"/Documents/private",Text:"alpha"});err!=nil{t.Fatal(err)}
 if _,err=b.SwitchProfile("beta");err==nil{t.Fatal("active switch accepted")}
 if _,err=b.Dispatch(engine.Action{ID:"logout",Expected:3,Kind:"logout"});err!=nil{t.Fatal(err)}
 s,err:=b.SwitchProfile("beta");if err!=nil||s.Profile!="beta"||s.Session!="OFF"{t.Fatal(s.Profile,err)}
 for i,k:=range []string{"boot","login"}{if _,err=b.Dispatch(engine.Action{ID:k,Kind:k,Expected:uint64(i)});err!=nil{t.Fatal(err)}}
 if _,ok:=b.Snapshot().Files[engine.Home+"/Documents/private"];ok{t.Fatal("profile leak")}
 if _,err=b.Dispatch(engine.Action{ID:"logout",Expected:2,Kind:"logout"});err!=nil{t.Fatal(err)}
 s,err=b.SwitchProfile("alpha");if err!=nil||s.Session!="LOGIN"{t.Fatal(err)}
 if _,err=b.Dispatch(engine.Action{ID:"login-again",Expected:s.Revision,Kind:"login"});err!=nil{t.Fatal(err)}
 r,err:=b.Dispatch(engine.Action{ID:"read",Expected:b.Snapshot().Revision,Kind:"file.read",Path:engine.Home+"/Documents/private"});if err!=nil||r.Output!="alpha"{t.Fatal(r.Output,err)}
}
