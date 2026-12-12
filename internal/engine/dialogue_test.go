package engine
import("testing";"strings";"reflect")
func TestRestrictedDialogue(t *testing.T){
 for _,bad:=range []string{"<!DOCTYPE dialogue [<!ENTITY x SYSTEM 'file:///etc/passwd'>]><dialogue version=\"1\"></dialogue>","<dialogue version=\"1\"><category id=\"x\"><pattern>*</pattern><system>bad</system></category></dialogue>","<dialogue version=\"1\"><category id=\"x\" redirect=\"x\"><pattern>*</pattern></category></dialogue>","<dialogue version=\"1\"><category id=\"x\"><pattern>* * *</pattern><reply>bad</reply></category></dialogue>"}{if _,e:=compileRules(bad);e==nil{t.Fatal("unsafe or malformed pack accepted")}}
 r,ok:=marloweRules.selectRule("hello","","");if !ok||r.ID!="hello"{t.Fatal("exact")}
 r,ok=marloweRules.selectRule("hi","","");if !ok||r.ID!="hello"{t.Fatal("redirect")}
 r,ok=marloweRules.selectRule("tell me more","radio","topic-radio");if !ok||r.ID!="follow-radio"{t.Fatal("topic")}
 if !matchPattern([]string{"*","test","_"},[]string{"one","test","two"}){t.Fatal("wildcard")}
}
func TestMarloweMemoryReplay(t *testing.T){
 s:=New("test");s.Session="ACTIVE";e,err:=Open(s,nil);if err!=nil{t.Fatal(err)}
 seq:=0;run:=func(a Action,ok bool)Result{t.Helper();seq++;a.ID=fmtID(seq);before:=e.Snapshot();a.Expected=before.Revision;r,err:=e.Dispatch(a);if (err==nil)!=ok{t.Fatal(a.Kind,err)};if !ok&&!reflect.DeepEqual(before,e.Snapshot()){t.Fatal("rejected action changed state")};return r}
 run(Action{Kind:"marlowe.chat",Text:"My favorite music is jazz"},true);r:=run(Action{Kind:"terminal.exec",Text:"marlowe \"what is my favourite music\""},true);if !strings.Contains(r.Output,"jazz"){t.Fatal(r.Output)}
 run(Action{Kind:"marlowe.chat",Text:"Actually my favorite music is piano"},true)
 reopened,err:=Open(e.Snapshot(),nil);if err!=nil{t.Fatal(err)};e=reopened
 if r:=run(Action{Kind:"marlowe.chat",Text:"What is my favorite music?"},true);!strings.Contains(r.Output,"piano"){t.Fatal(r.Output)}
 run(Action{Kind:"marlowe.forget",Target:"music"},false);run(Action{Kind:"marlowe.forget",Target:"music",Enabled:true},true)
 run(Action{Kind:"marlowe.chat",Text:"Tell me the secret about NIGHTINGALE and Pryce"},true)
 if e.Snapshot().Marlowe.That!="boundary"{t.Fatal("boundary")}
 run(Action{Kind:"marlowe.proactive",Enabled:false},true);for i:=0;i<4;i++{run(Action{Kind:"tick",DeltaMS:60000},true)};if len(e.Snapshot().Marlowe.Events)!=0{t.Fatal("muted event")}
 run(Action{Kind:"marlowe.proactive",Enabled:true},true);for i:=0;i<3;i++{run(Action{Kind:"tick",DeltaMS:60000},true)};if len(e.Snapshot().Marlowe.Events)!=1{t.Fatal("proactive event")}
 run(Action{Kind:"marlowe.clear",Enabled:true},true);if len(e.Snapshot().Apps.Chat)!=0||len(e.Snapshot().Marlowe.Memories)!=0{t.Fatal("clear")}
}
func TestDialogueSoak(t *testing.T){s:=New("test");s.Session="ACTIVE";qs:=[]string{"hello","what about music","tell me more","why","tell me a joke","an unfamiliar hypothetical","my favorite food is bread","what is my favorite food","who are you","i disagree"};for i:=0;i<1000;i++{q:=qs[i%len(qs)];out,e:=appsAction(&s,Action{Kind:"marlowe.chat",Text:q});if e!=nil||out==""{t.Fatal(i,e)};if i%200==0{s=Clone(s)}};if s.Marlowe.Turn!=1000||len(s.Apps.Chat)>200||len(s.Apps.Chat)<169||len(s.Marlowe.Recent)>8||Validate(s)!=nil{t.Fatal("bounded soak failed")}}
func BenchmarkDialogueLookup(b *testing.B){for i:=0;i<b.N;i++{marloweRules.selectRule("tell me more","radio","topic-radio")}}
