package engine
import("testing";"strings")
func TestPersistentSourceConsequence(t *testing.T){
 s:=New("test");s.Session="ACTIVE";e,err:=Open(s,nil);if err!=nil{t.Fatal(err)}
 seq:=0;run:=func(a Action,ok bool)Result{t.Helper();seq++;a.ID=fmtID(seq);a.Expected=e.Snapshot().Revision;r,err:=e.Dispatch(a);if (err==nil)!=ok{t.Fatal(a.Kind,err)};return r}
 run(Action{Kind:"whaxon.start"},true)
 r:=run(Action{Kind:"whaxon.debrief"},true);if strings.Contains(r.Output,"F01")||strings.Contains(r.Output,"dispatch.txt"){t.Fatal("unseen clue exposed")}
 run(Action{Kind:"file.read",Path:labRoot+"/dispatch.txt"},true)
 r=run(Action{Kind:"whaxon.debrief"},true);if !strings.Contains(r.Output,"F01")||!strings.Contains(r.Output,"corroboration"){t.Fatal(r.Output)}
 run(Action{Kind:"contact.interview",Target:"vance",Path:"dispatch",Text:"review evidence",Enabled:true},true)
 run(Action{Kind:"contact.renounce",Target:"vance"},false)
 run(Action{Kind:"contact.renounce",Target:"vance",Enabled:true},true)
 e,err=Open(e.Snapshot(),nil);if err!=nil{t.Fatal(err)}
 run(Action{Kind:"contact.clear",Target:"vance",Enabled:true},true)
 run(Action{Kind:"contact.chat",Target:"vance",Text:"hello"},false)
 run(Action{Kind:"file.read",Path:labRoot+"/receipt.txt"},true)
 for _,id:=range []string{"F01","F02"}{run(Action{Kind:"whaxon.validate",Target:id},true);run(Action{Kind:"whaxon.seal",Target:id},true)}
 r=run(Action{Kind:"whaxon.report.preview"},true);run(Action{Kind:"whaxon.report.submit",Enabled:true,Text:r.State.Investigation.Pending},true)
 run(Action{Kind:"whaxon.start",Target:proofID},true)
 if e.Snapshot().World.Contacts["vance"].Status!="withdrawn"{t.Fatal("source reset")}
}
