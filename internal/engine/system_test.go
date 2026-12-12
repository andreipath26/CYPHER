package engine
import("testing";"reflect")
func TestSystemVolumeAndRegistry(t *testing.T){
 s:=New("test");s.Session="ACTIVE";e,err:=Open(s,nil);if err!=nil{t.Fatal(err)}
 n:=0;run:=func(a Action,ok bool){t.Helper();n++;a.ID=fmtID(n);before:=e.Snapshot();a.Expected=before.Revision;_,err:=e.Dispatch(a);if (err==nil)!=ok{t.Fatal(a.Kind,err)};if !ok&&!reflect.DeepEqual(before,e.Snapshot()){t.Fatal("failed mutation")}}
 run(Action{Kind:"file.write",Path:Vault+"/secret",Text:"private"},false)
 run(Action{Kind:"volume.unlock"},false);run(Action{Kind:"volume.unlock",Enabled:true},true)
 run(Action{Kind:"file.write",Path:Vault+"/secret",Text:"private"},true)
 run(Action{Kind:"file.cwd",Path:Vault},true);run(Action{Kind:"volume.lock"},true)
 if e.Snapshot().CWD!=Home{t.Fatal("cwd not reset")}
 run(Action{Kind:"file.read",Path:Vault+"/secret"},false);run(Action{Kind:"file.copy",Path:Vault,Target:Home+"/copy"},false)
 run(Action{Kind:"extension.pin",Target:"untrusted",Enabled:true},false)
 run(Action{Kind:"extension.pin",Target:"cypher.contrast"},false);run(Action{Kind:"extension.pin",Target:"cypher.contrast",Enabled:true},true)
 if len(e.Snapshot().Packages)!=1{t.Fatal("pin missing")}
 run(Action{Kind:"extension.unpin",Target:"cypher.contrast",Enabled:true},true)
 if len(e.Snapshot().Packages)!=0{t.Fatal("pin retained")}
 if Resources(e.Snapshot()).Bytes<=0{t.Fatal("resource count")}
}
func TestLegacyMigration(t *testing.T){s:=New("test");s.Version=1;s.System=SystemState{};delete(s.Files,Vault);s.Files[Home+"/Documents/keep"]=Node{Owner:"operative",Mode:0600,Text:"keep"};m,e:=Migrate(s);if e!=nil||m.Version!=Version||!m.System.VolumeLocked||m.Files[Home+"/Documents/keep"].Text!="keep"{t.Fatal(e)}}

func TestVolumeLockRedactsReplay(t *testing.T){
 s:=New("test");s.Session="ACTIVE";e,err:=Open(s,nil);if err!=nil{t.Fatal(err)}
 for i,a:=range []Action{{ID:"unlock",Kind:"volume.unlock",Enabled:true},{ID:"create",Kind:"file.write",Path:Vault+"/secret",Text:"private"},{ID:"read",Kind:"file.read",Path:Vault+"/secret"},{ID:"lock",Kind:"volume.lock"}}{a.Expected=uint64(i);if _,err=e.Dispatch(a);err!=nil{t.Fatal(err)}}
 r,err:=e.Dispatch(Action{ID:"read",Kind:"file.read",Path:Vault+"/secret",Expected:2});if err!=nil||!r.Duplicate||r.Output!=""{t.Fatal("locked replay disclosure",err)}
}

func TestMalformedLegacyDoesNotPanic(t *testing.T){s:=New("test");s.Version=1;s.Files=nil;s.System=SystemState{};if _,err:=Migrate(s);err==nil{t.Fatal("missing files accepted")}}
