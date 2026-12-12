package engine
import("strings";"testing";"reflect")
func TestTrainingInvestigation(t *testing.T){
 s:=New("test");s.Session="ACTIVE";e,err:=Open(s,nil);if err!=nil{t.Fatal(err)}
 seq:=0;run:=func(a Action,ok bool)Result{t.Helper();seq++;a.ID=fmtID(seq);before:=e.Snapshot();a.Expected=before.Revision;r,err:=e.Dispatch(a);if (err==nil)!=ok{t.Fatalf("%s: %v",a.Kind,err)};if !ok&&!reflect.DeepEqual(before,e.Snapshot()){t.Fatal("failed action changed state")};return r}
 run(Action{Kind:"whaxon.start"},true)
 run(Action{Kind:"whaxon.validate",Target:"F01"},false)
 run(Action{Kind:"file.read",Path:labRoot+"/dispatch.txt"},true)
 run(Action{Kind:"file.read",Path:labRoot+"/dispatch.txt"},true)
 if len(e.Snapshot().Investigation.Findings)!=1{t.Fatal("duplicate observation")}
 run(Action{Kind:"whaxon.validate",Target:"F01"},false)
 run(Action{Kind:"file.write",Path:labRoot+"/receipt.txt",Text:"tampered"},false)
 run(Action{Kind:"terminal.exec",Text:"cat "+labRoot+"/receipt.txt"},true)
 run(Action{Kind:"terminal.exec",Text:"whaxon validate F01"},true)
 run(Action{Kind:"whaxon.validate",Target:"F02"},true)
 run(Action{Kind:"whaxon.seal",Target:"F01"},true)
 run(Action{Kind:"whaxon.seal",Target:"F01"},true)
 if len(e.Snapshot().Investigation.Seals)!=1{t.Fatal("duplicate seal")}
 run(Action{Kind:"whaxon.report.preview"},true)
 if e.Snapshot().Investigation.Pending!=""{t.Fatal("incomplete confirmation")}
 run(Action{Kind:"whaxon.seal",Target:"F02"},true)
 run(Action{Kind:"file.read",Path:labRoot+"/note.txt"},true)
 run(Action{Kind:"whaxon.validate",Target:"F03"},true)
 run(Action{Kind:"whaxon.seal",Target:"F03"},false)
 r:=run(Action{Kind:"terminal.exec",Text:"whaxon report preview"},true)
 token:=r.State.Investigation.Pending;if token==""||!strings.Contains(r.Output,token){t.Fatal("missing confirmation")}
 run(Action{Kind:"whaxon.report.submit",Text:token},false)
 run(Action{Kind:"whaxon.hypothesis",Text:"Possible diversion"},true)
 run(Action{Kind:"whaxon.report.submit",Text:token,Enabled:true},false)
 r=run(Action{Kind:"whaxon.report.preview"},true);token=r.State.Investigation.Pending
 tampered:=Clone(r.State);tampered.Investigation.Seals[0].Record.ArtifactSHA256=strings.Repeat("a",64);if Validate(tampered)==nil{t.Fatal("tampered seal accepted")}
 run(Action{Kind:"terminal.exec",Text:"whaxon report submit "+token},true)
 if e.Snapshot().Investigation.Submitted==""{t.Fatal("missing submission")}
 run(Action{Kind:"whaxon.hypothesis",Text:"rewrite"},false)
 if err:=Validate(e.Snapshot());err!=nil{t.Fatal(err)}
}
func TestTrainingLockInvalidatesConfirmation(t *testing.T){
 s:=New("test");s.Session="ACTIVE";seedLab(&s);s.Investigation=&Investigation{ID:labID,Attempt:"test",Reads:map[string]bool{},Findings:map[string]Finding{},Links:map[string]string{}}
 for _,d:=range labSources[:2]{observe(&s,d.Path,s.Files[d.Path])}
 for _,id:=range []string{"F01","F02"}{if _,err:=investigate(&s,Action{Kind:"whaxon.validate",Target:id});err!=nil{t.Fatal(err)};if _,err:=investigate(&s,Action{Kind:"whaxon.seal",Target:id});err!=nil{t.Fatal(err)}}
 if _,err:=investigate(&s,Action{Kind:"whaxon.report.preview"});err!=nil{t.Fatal(err)}
 if s.Investigation.Pending==""{t.Fatal("no token")};e,err:=Open(s,nil);if err!=nil{t.Fatal(err)};if _,err=e.Dispatch(Action{ID:"lock",Kind:"lock"});err!=nil{t.Fatal(err)};if e.Snapshot().Investigation.Pending!=""{t.Fatal("lock retained confirmation")}
}
