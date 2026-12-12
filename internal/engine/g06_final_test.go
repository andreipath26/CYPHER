package engine
import("testing";"strings")
func TestG06CanonicalComparisonAndReservedMail(t *testing.T){
 s:=New("test");s.Session="ACTIVE";e,err:=Open(s,nil);if err!=nil{t.Fatal(err)}
 seq:=0;run:=func(a Action)Result{t.Helper();seq++;a.ID=fmtID(seq);a.Expected=e.Snapshot().Revision;r,err:=e.Dispatch(a);if err!=nil{t.Fatal(a.Kind,err)};return r}
 run(Action{Kind:"campaign.start",Enabled:true});run(Action{Kind:"mail.read",Target:"m01-brief"});run(Action{Kind:"mission.accept",Enabled:true})
 for _,p:=range []string{"lot17-a.txt","lot17-b.txt"}{run(Action{Kind:"file.read",Path:monacoRoot+"/"+p})}
 r:=run(Action{Kind:"mission.preview",Target:"send-a"});r=run(Action{Kind:"mission.confirm",Enabled:true,Text:r.State.Mission.Pending});if r.State.Mission.Outcome!="handed-real"{t.Fatal("canonical comparison outcome",r.Output)}
 r=run(Action{Kind:"mail.read",Target:"m01-debrief"});if strings.Contains(r.Output,"independent provenance established"){t.Fatal("overstated evidence")}
 run(Action{Kind:"mission.archive",Enabled:true})
}
func TestG06MailCapacityReservation(t *testing.T){
 s:=New("test");s.Session="ACTIVE";if s.Apps==nil{initApps(&s)}
 for len(s.Apps.Mail)<60{s.Apps.Mail=append(s.Apps.Mail,LocalMail{ID:fmtID(len(s.Apps.Mail)+1000),From:"operative@bureau.example",To:"bureau@bureau.example",Subject:"Saved correspondence",Body:"Local",Folder:"Sent",Read:true})}
 e,err:=Open(s,nil);if err!=nil{t.Fatal(err)}
 seq:=0;run:=func(a Action)Result{t.Helper();seq++;a.ID=fmtID(seq);a.Expected=e.Snapshot().Revision;r,err:=e.Dispatch(a);if err!=nil{t.Fatal(a.Kind,err)};return r}
 run(Action{Kind:"campaign.start",Enabled:true});run(Action{Kind:"mail.read",Target:"m01-brief"});run(Action{Kind:"mission.accept",Enabled:true})
 run(Action{Kind:"mail.draft",Target:"bureau@bureau.example",Path:"Test",Text:"Local"})
 if _,err=e.Dispatch(Action{ID:"capacity-probe",Expected:e.Snapshot().Revision,Kind:"mail.send",Enabled:true});err==nil{t.Fatal("reserved slot used")}
 for i:=0;i<3;i++{run(Action{Kind:"mission.connect",Target:"private.example"})}
 run(Action{Kind:"mail.read",Target:"m01-recovery"});run(Action{Kind:"mission.recover",Enabled:true});run(Action{Kind:"file.read",Path:monacoRoot+"/lot17-a.txt"})
 r:=run(Action{Kind:"mission.preview",Target:"leak-a"});run(Action{Kind:"mission.confirm",Enabled:true,Text:r.State.Mission.Pending});run(Action{Kind:"mail.read",Target:"m01-debrief"})
 if len(e.Snapshot().Apps.Mail)!=64{t.Fatal("reserved mail not delivered")}
}
