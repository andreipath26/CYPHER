package engine
import("testing";"strings")
func TestG06CampaignEntryRecoveryAndAssessment(t *testing.T){
 s:=New("test");s.Session="ACTIVE";e,err:=Open(s,nil);if err!=nil{t.Fatal(err)}
 seq:=0;run:=func(a Action)Result{t.Helper();seq++;a.ID=fmtID(seq);a.Expected=e.Snapshot().Revision;r,err:=e.Dispatch(a);if err!=nil{t.Fatal(a.Kind,err)};return r}
 run(Action{Kind:"campaign.start",Enabled:true});r:=run(Action{Kind:"file.read",Path:monacoContractPath});if !strings.Contains(r.Output,"VIOLETTA"){t.Fatal(r.Output)}
 run(Action{Kind:"mail.read",Target:"m01-brief"});run(Action{Kind:"mission.accept",Enabled:true})
 r=run(Action{Kind:"whaxon.report.preview"});if strings.Contains(r.Output,"M01A")||!strings.Contains(r.Output,"not a signed report")||r.State.Investigation.Pending!=""{t.Fatal(r.Output)}
 run(Action{Kind:"file.read",Path:monacoRoot+"/lot17-a.txt"});r=run(Action{Kind:"whaxon.report.preview"});if !strings.Contains(r.Output,"M01A")||strings.Contains(r.Output,"M01B"){t.Fatal(r.Output)}
 for i:=0;i<3;i++{run(Action{Kind:"mission.connect",Target:"private.example"})}
 r=run(Action{Kind:"mail.read",Target:"m01-recovery"});if !strings.Contains(r.Output,"original restrictions"){t.Fatal(r.Output)}
 run(Action{Kind:"mission.recover",Enabled:true});if !e.Snapshot().Investigation.Reads["document-a"]{t.Fatal("lost observation")}
}
