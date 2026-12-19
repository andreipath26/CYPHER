package engine
import("testing";"strings")
func TestMonacoFirstSlice(t *testing.T){
 for _,choice:=range []string{"send-a","send-b","leak-a","gamble"}{t.Run(choice,func(t *testing.T){
 s:=New("test");s.Session="ACTIVE";e,err:=Open(s,nil);if err!=nil{t.Fatal(err)}
 seq:=0;run:=func(a Action,ok bool)Result{t.Helper();seq++;a.ID=fmtID(seq);a.Expected=e.Snapshot().Revision;r,err:=e.Dispatch(a);if (err==nil)!=ok{t.Fatal(a.Kind,err)};return r}
 run(Action{Kind:"whaxon.start",Target:monacoID},false);run(Action{Kind:"mission.offer"},true);run(Action{Kind:"mission.accept",Enabled:true},false)
 run(Action{Kind:"mail.read",Target:"m01-brief"},true);run(Action{Kind:"mission.accept",Enabled:true},true)
 readMonacoTestRecord(e.Snapshot(),func(a Action)Result{return run(a,true)},"/lot17-a.txt")
 if choice!="gamble"&&choice!="leak-a"{readMonacoTestRecord(e.Snapshot(),func(a Action)Result{return run(a,true)},"/lot17-b.txt")}
 if choice=="send-a"{for _,p:=range []string{"seating.txt","correspondence.txt"}{readMonacoTestRecord(e.Snapshot(),func(a Action)Result{return run(a,true)},"/"+p)};for _,id:=range []string{"M01C","M01D"}{run(Action{Kind:"whaxon.validate",Target:id},true);run(Action{Kind:"whaxon.seal",Target:id},true)}}
 target:=choice;if choice=="gamble"{target="send-a"}
 r:=run(Action{Kind:"mission.preview",Target:target},true);token:=r.State.Mission.Pending
 run(Action{Kind:"mission.confirm",Text:token},false)
 r=run(Action{Kind:"mission.confirm",Enabled:true,Text:token},true)
 want:=map[string]string{"send-a":"handed-real","send-b":"sent-decoy","leak-a":"leaked","gamble":"gambled"}[choice];if r.State.Mission.Outcome!=want{t.Fatal(r.State.Mission)}
 if _,err=Open(r.State,nil);err!=nil{t.Fatal(err)}
 run(Action{Kind:"mission.confirm",Enabled:true,Text:token},false)
 })}}
func TestMonacoRecoveryAndForensicRoute(t *testing.T){
 s:=New("test");s.Session="ACTIVE";e,_:=Open(s,nil);seq:=0
 run:=func(a Action)Result{t.Helper();seq++;a.ID=fmtID(seq);a.Expected=e.Snapshot().Revision;r,err:=e.Dispatch(a);if err!=nil{t.Fatal(a.Kind,err)};return r}
 run(Action{Kind:"mission.offer"});run(Action{Kind:"mail.read",Target:"m01-brief"});run(Action{Kind:"mission.accept",Enabled:true})
 for _,p:=range []string{"lot17-a.txt","lot17-b.txt","access-log.txt","time-register.txt"}{readMonacoTestRecord(e.Snapshot(),run,"/"+p)}
 for _,id:=range []string{"M01E","M01F"}{run(Action{Kind:"whaxon.validate",Target:id});run(Action{Kind:"whaxon.seal",Target:id})}
 for i:=0;i<45;i++{run(Action{Kind:"tick",DeltaMS:60000})}
 if e.Snapshot().Mission.Status!="RECOVERY"{t.Fatal("recovery")}
 run(Action{Kind:"mission.recover",Enabled:true});if len(e.Snapshot().Investigation.Seals)!=2{t.Fatal("lost evidence")}
 r:=run(Action{Kind:"mission.preview",Target:"send-a"});r=run(Action{Kind:"mission.confirm",Enabled:true,Text:r.State.Mission.Pending});if !strings.Contains(r.Output,"handed-real"){t.Fatal(r.Output)}
}
