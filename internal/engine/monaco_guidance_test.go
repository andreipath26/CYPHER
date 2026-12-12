package engine
import("testing";"strings")
func TestMonacoKnowledgeAndDecisionPreview(t *testing.T){
 s:=New("test");s.Session="ACTIVE";e,err:=Open(s,nil);if err!=nil{t.Fatal(err)}
 seq:=0;run:=func(a Action)Result{t.Helper();seq++;a.ID=fmtID(seq);a.Expected=e.Snapshot().Revision;r,err:=e.Dispatch(a);if err!=nil{t.Fatal(a.Kind,err)};return r}
 run(Action{Kind:"mission.offer"});run(Action{Kind:"mail.read",Target:"m01-brief"});run(Action{Kind:"mission.accept",Enabled:true})
 r:=run(Action{Kind:"marlowe.chat",Text:"What does NIGHTINGALE mean?"});if strings.Contains(r.Output,"NIGHTINGALE"){t.Fatal("unobserved metadata leaked")}
 p,err:=PlanDialogue(e.Snapshot(),"knowledge-probe","What does NIGHTINGALE mean?");if err!=nil||p.Eligible{t.Fatal("knowledge routed to model",err)}
 run(Action{Kind:"file.read",Path:monacoRoot+"/lot17-a.txt"});r=run(Action{Kind:"marlowe.chat",Text:"What does NIGHTINGALE mean?"});if !strings.Contains(r.Output,"NIGHTINGALE appears"){t.Fatal(r.Output)}
 r=run(Action{Kind:"mission.preview",Target:"send-a"});if !strings.Contains(r.Output,"Recipient: Bureau")||!strings.Contains(r.Output,"Comparison incomplete"){t.Fatal(r.Output)}
 old:=r.State.Mission.Pending;run(Action{Kind:"file.read",Path:monacoRoot+"/lot17-b.txt"});if e.Snapshot().Mission.Pending!=""{t.Fatal("stale token")}
 if _,err=e.Dispatch(Action{ID:"old-confirm",Expected:e.Snapshot().Revision,Kind:"mission.confirm",Enabled:true,Text:old});err==nil{t.Fatal("accepted stale decision")}
}
