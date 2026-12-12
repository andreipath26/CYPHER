package engine
import("testing";"strings")
func TestMonacoHeatAndRecovery(t *testing.T){
 s:=New("test");s.Session="ACTIVE";e,err:=Open(s,nil);if err!=nil{t.Fatal(err)}
 seq:=0;run:=func(a Action)Result{t.Helper();seq++;a.ID=fmtID(seq);a.Expected=e.Snapshot().Revision;r,err:=e.Dispatch(a);if err!=nil{t.Fatal(a.Kind,err)};return r}
 run(Action{Kind:"mission.offer"});run(Action{Kind:"mail.read",Target:"m01-brief"});run(Action{Kind:"mission.accept",Enabled:true});run(Action{Kind:"file.read",Path:monacoRoot+"/lot17-a.txt"})
 run(Action{Kind:"mission.connect",Target:"auction.example"});if e.Snapshot().Mission.Heat!=0{t.Fatal("authorized connection penalized")}
 a:=Action{ID:"scope-unique",Expected:e.Snapshot().Revision,Kind:"mission.connect",Target:"private.example"};r,err:=e.Dispatch(a);if err!=nil||!strings.Contains(r.Output,"DENIED")||r.State.Mission.Heat!=1{t.Fatal(r.Output,err)}
 r,err=e.Dispatch(a);if err!=nil||!r.Duplicate||r.State.Mission.Heat!=1{t.Fatal("duplicate penalty",err)}
 run(Action{Kind:"whaxon.host",Target:"private.example"});run(Action{Kind:"mission.connect",Target:"private.example"})
 if e.Snapshot().Mission.Status!="RECOVERY"||!e.Snapshot().Investigation.Reads["document-a"]{t.Fatal("lost recovery")}
 e,err=Open(e.Snapshot(),nil);if err!=nil{t.Fatal(err)}
 run(Action{Kind:"mission.recover",Enabled:true});if e.Snapshot().Mission.Heat!=0||e.Snapshot().Mission.Violations!=3{t.Fatal("invalid recovery")}
 r=run(Action{Kind:"mission.preview",Target:"leak-a"});run(Action{Kind:"mission.confirm",Enabled:true,Text:r.State.Mission.Pending})
 r=run(Action{Kind:"mission.debrief"});if !strings.Contains(r.Output,"outside"){t.Fatal(r.Output)}
 r=run(Action{Kind:"mail.read",Target:"m01-debrief"});if !strings.Contains(r.Output,"irreversible"){t.Fatal(r.Output)}
}
