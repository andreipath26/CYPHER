package engine
import("testing";"strings")
func TestMonacoProgressHintsAndOrientation(t *testing.T){
 s:=New("test");s.Session="ACTIVE";e,err:=Open(s,nil);if err!=nil{t.Fatal(err)}
 seq:=0;run:=func(a Action)Result{t.Helper();seq++;a.ID=fmtID(seq);a.Expected=e.Snapshot().Revision;r,err:=e.Dispatch(a);if err!=nil{t.Fatal(a.Kind,err)};return r}
 run(Action{Kind:"mission.offer"});run(Action{Kind:"mail.read",Target:"m01-brief"});run(Action{Kind:"mission.accept",Enabled:true})
 r:=run(Action{Kind:"mail.read",Target:"m01-orientation"});if !strings.Contains(r.Output,"independent registry"){t.Fatal(r.Output)}
 r=run(Action{Kind:"mission.progress"});if !strings.Contains(r.Output,"Observed records: 0")||strings.Contains(r.Output,"NIGHTINGALE"){t.Fatal(r.Output)}
 for _,p:=range []string{"lot17-a.txt","lot17-b.txt"}{run(Action{Kind:"file.read",Path:monacoRoot+"/"+p})}
 for _,id:=range []string{"M01A","M01B"}{run(Action{Kind:"whaxon.validate",Target:id});run(Action{Kind:"whaxon.seal",Target:id})}
 // Generic report coverage must not be mistaken for established campaign provenance.
 r=run(Action{Kind:"marlowe.chat",Text:"hint"});if !strings.Contains(r.Output,"independent"){t.Fatal(r.Output)}
 for _,p:=range []string{"seating.txt","correspondence.txt"}{run(Action{Kind:"file.read",Path:monacoRoot+"/"+p})}
 for _,id:=range []string{"M01C","M01D"}{run(Action{Kind:"whaxon.validate",Target:id});run(Action{Kind:"whaxon.seal",Target:id})}
 r=run(Action{Kind:"mission.progress"});if !strings.Contains(r.Output,"Independent provenance: social"){t.Fatal(r.Output)}
 r=run(Action{Kind:"marlowe.chat",Text:"hint"});if !strings.Contains(r.Output,"recipient"){t.Fatal(r.Output)}
}
