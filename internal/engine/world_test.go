package engine
import("testing";"strings";"reflect")
func TestWorldLifecycle(t *testing.T){
 s:=New("test");s.Session="ACTIVE";e,err:=Open(s,nil);if err!=nil{t.Fatal(err)}
 seq:=0;run:=func(a Action,ok bool)Result{t.Helper();seq++;a.ID=fmtID(seq);before:=e.Snapshot();a.Expected=before.Revision;r,err:=e.Dispatch(a);if (err==nil)!=ok{t.Fatal(a.Kind,err)};if !ok&&!reflect.DeepEqual(before,e.Snapshot()){t.Fatal("failed action changed state")};return r}
 run(Action{Kind:"contact.chat",Target:"marlowe",Text:"hello"},false)
 run(Action{Kind:"contact.chat",Target:"vance",Text:"What about motive?"},true)
 run(Action{Kind:"contact.chat",Target:"shaw",Text:"How is the bakery?"},true)
 if !strings.Contains(e.Snapshot().World.Contacts["shaw"].Messages[1].Text,"bread"){t.Fatal("voice")}
 run(Action{Kind:"contact.interview",Target:"vance",Path:"dispatch",Text:"review",Enabled:true},false)
 run(Action{Kind:"whaxon.start"},true)
 run(Action{Kind:"contact.interview",Target:"vance",Path:"dispatch",Text:"review",Enabled:true},false)
 run(Action{Kind:"file.read",Path:labRoot+"/dispatch.txt"},true)
 run(Action{Kind:"contact.interview",Target:"vance",Path:"dispatch",Text:"review evidence",Enabled:true},true)
 if e.Snapshot().Investigation.Findings["F01"].Verdict!="UNVALIDATED"{t.Fatal("expert bypass")}
 r:=run(Action{Kind:"favor.offer",Target:"ruiz"},true);id:=r.State.World.Favors[0].ID
 run(Action{Kind:"favor.accept",Target:id},false);run(Action{Kind:"favor.accept",Target:id,Enabled:true},true)
 if e.Snapshot().World.Balance!=950||e.Snapshot().World.Contacts["ruiz"].Debt!=1{t.Fatal("ledger")}
 run(Action{Kind:"favor.accept",Target:id,Enabled:true},false);run(Action{Kind:"favor.settle",Target:id,Enabled:true},true)
 run(Action{Kind:"tick",DeltaMS:60000},true);run(Action{Kind:"tick",DeltaMS:60000},true)
 if len(e.Snapshot().World.News)!=2||len(e.Snapshot().Apps.Mail)!=2{t.Fatal("scheduled delivery")}
 run(Action{Kind:"mail.attachment.save",Target:"g05-reference",Path:"provenance",Enabled:true},true)
 run(Action{Kind:"mail.attachment.save",Target:"g05-reference",Path:"provenance",Enabled:true},false)
 if r:=run(Action{Kind:"browser.go",Target:"bulletin.example"},true);!strings.Contains(r.Output,"Training library updated"){t.Fatal("dynamic page")}
 if e.Snapshot().World.Contacts["ruiz"].Debt!=0{t.Fatal("debt")}
}
func TestContactQueue(t *testing.T){
 s:=New("test");s.Session="ACTIVE";s.TimeMS=10*60000;ensureWorld(&s);s.World.Events=nil
 e,err:=Open(s,nil);if err!=nil{t.Fatal(err)}
 r,err:=e.Dispatch(Action{ID:"queued",Kind:"contact.chat",Target:"vance",Text:"evidence"});if err!=nil||len(r.State.World.Events)!=1||len(r.State.World.Contacts["vance"].Messages)!=1{t.Fatal(err)}
 for i:=0;i<2;i++{_,err=e.Dispatch(Action{ID:fmtID(i+1),Expected:e.Snapshot().Revision,Kind:"tick",DeltaMS:60000});if err!=nil{t.Fatal(err)}}
 if len(e.Snapshot().World.Events)!=0||len(e.Snapshot().World.Contacts["vance"].Messages)!=2{t.Fatal("queued reply")}
}
