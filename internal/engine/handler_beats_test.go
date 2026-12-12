package engine
import("testing";"strings")
func TestHandlerBeat(t *testing.T){
 s:=New("test");s.Session="ACTIVE";e,err:=Open(s,nil);if err!=nil{t.Fatal(err)}
 seq:=0;run:=func(a Action)Result{t.Helper();seq++;a.ID=fmtID(seq);a.Expected=e.Snapshot().Revision;r,err:=e.Dispatch(a);if err!=nil{t.Fatal(a.Kind,err)};return r}
 run(Action{Kind:"whaxon.start",Target:proofID})
 if r:=run(Action{Kind:"marlowe.chat",Text:"ask about the contradiction"});strings.Contains(r.Output,"typing"){t.Fatal("premature beat")}
 run(Action{Kind:"tick",DeltaMS:60000});run(Action{Kind:"tick",DeltaMS:30000})
 if e.Snapshot().Marlowe.Beat.Tier!=1{t.Fatal("first hint")}
 for _,p:=range []string{"fragment-b.txt","claim.txt"}{run(Action{Kind:"file.read",Path:proofRoot+"/"+p})}
 run(Action{Kind:"whaxon.validate",Target:"P03"});if e.Snapshot().Marlowe.Beat.Tier!=0{t.Fatal("progress did not reset hint")}
 run(Action{Kind:"marlowe.proactive",Enabled:false})
 for tier:=1;tier<=4;tier++{run(Action{Kind:"marlowe.chat",Text:"hint"});if e.Snapshot().Marlowe.Beat.Tier!=tier{t.Fatal("manual escalation",tier)}}
 r:=run(Action{Kind:"marlowe.chat",Text:"ask about the contradiction"});if !strings.Contains(r.Output,"typing"){t.Fatal(r.Output)}
 run(Action{Kind:"tick",DeltaMS:2999});if e.Snapshot().Marlowe.Beat.SilenceObserved{t.Fatal("early silence")}
 run(Action{Kind:"marlowe.chat",Text:"hello"});run(Action{Kind:"tick",DeltaMS:1})
 if b:=e.Snapshot().Marlowe.Beat;!b.SilenceObserved||b.SilenceDue!=0{t.Fatal("silence not observed")}
 r=run(Action{Kind:"marlowe.chat",Text:"ask about the contradiction"});if strings.Contains(r.Output,"typing"){t.Fatal("repeated beat")}
}
