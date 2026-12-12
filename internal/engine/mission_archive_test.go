package engine
import("testing";"strings")
func TestMonacoClosureDoesNotCertifyIncompleteEvidence(t *testing.T){
 for _,failed:=range []bool{false,true}{s:=New("test");s.Session="ACTIVE";e,err:=Open(s,nil);if err!=nil{t.Fatal(err)}
 seq:=0;run:=func(a Action)Result{t.Helper();seq++;a.ID=fmtID(seq);a.Expected=e.Snapshot().Revision;r,err:=e.Dispatch(a);if err!=nil{t.Fatal(a.Kind,err)};return r}
 run(Action{Kind:"mission.offer"});run(Action{Kind:"mail.read",Target:"m01-brief"});run(Action{Kind:"mission.accept",Enabled:true});run(Action{Kind:"file.read",Path:monacoRoot+"/lot17-a.txt"})
 if failed{for i:=0;i<3;i++{run(Action{Kind:"mission.connect",Target:"private.example"})};run(Action{Kind:"mission.recover",Enabled:true});for i:=0;i<3;i++{run(Action{Kind:"mission.connect",Target:"private.example"})}}else{r:=run(Action{Kind:"mission.preview",Target:"send-a"});run(Action{Kind:"mission.confirm",Enabled:true,Text:r.State.Mission.Pending})}
 r:=run(Action{Kind:"mission.archive",Enabled:true});if r.State.Investigation!=nil||len(r.State.CaseArchive)!=1{t.Fatal("closure not archived")};a:=r.State.CaseArchive[0]
 if a.Closure==nil||len(a.Artifacts)!=1||len(a.Seals)!=0||!strings.Contains(a.Report,"not certification"){t.Fatal("fabricated evidence",a)}
 e,err=Open(r.State,nil);if err!=nil{t.Fatal(err)}
 r=run(Action{Kind:"whaxon.archive.artifact",Path:a.Attempt,Target:"document-a"});if !strings.Contains(r.Output,"NIGHTINGALE"){t.Fatal("lost original")}
 run(Action{Kind:"whaxon.start",Target:labID})
 if e.Snapshot().Mission.Status!=a.Closure.Status{t.Fatal("lost campaign consequence")}
 }}
