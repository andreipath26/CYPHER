package engine
import("testing";"strings")
func TestConsentedContactReactions(t *testing.T){
 s:=New("test");s.Session="ACTIVE";e,err:=Open(s,nil);if err!=nil{t.Fatal(err)}
 seq:=0;run:=func(a Action)Result{t.Helper();seq++;a.ID=fmtID(seq);a.Expected=e.Snapshot().Revision;r,err:=e.Dispatch(a);if err!=nil{t.Fatal(a.Kind,err)};return r}
 run(Action{Kind:"whaxon.start"})
 run(Action{Kind:"file.read",Path:labRoot+"/dispatch.txt"})
 run(Action{Kind:"contact.interview",Target:"vance",Path:"dispatch",Text:"Review evidence",Enabled:true})
 run(Action{Kind:"file.read",Path:labRoot+"/receipt.txt"})
 run(Action{Kind:"whaxon.validate",Target:"F01"});run(Action{Kind:"whaxon.seal",Target:"F01"})
 st:=e.Snapshot();c:=st.World.Contacts["vance"];if c.ReactionMask!=1||!strings.Contains(c.Messages[len(c.Messages)-1].Text,"preserved a record"){t.Fatal("missing reaction")};if len(st.World.Contacts["shaw"].Messages)!=0||len(st.World.Contacts["ruiz"].Messages)!=0{t.Fatal("unconsulted contacts received information")}
 n:=len(c.Messages);run(Action{Kind:"whaxon.seal",Target:"F01"});if len(e.Snapshot().World.Contacts["vance"].Messages)!=n{t.Fatal("duplicate reaction")}
 run(Action{Kind:"whaxon.validate",Target:"F02"});run(Action{Kind:"whaxon.seal",Target:"F02"})
 r:=run(Action{Kind:"whaxon.report.preview"});run(Action{Kind:"whaxon.report.submit",Enabled:true,Text:r.State.Investigation.Pending})
 if e.Snapshot().World.Contacts["vance"].ReactionMask!=5{t.Fatal("completion reaction")}
}
