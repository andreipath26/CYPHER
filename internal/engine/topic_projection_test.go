package engine
import("testing";"strings")
func TestOlderTopicProjection(t *testing.T){
 s:=New("test");s.Session="ACTIVE"
 for _,q:=range []string{"Tell me about radios","hello","hello","hello"}{if _,e:=appsAction(&s,Action{Kind:"marlowe.chat",Text:q});e!=nil{t.Fatal(e)}}
 p,e:=PlanDialogue(s,"older","What about radios?");if e!=nil{t.Fatal(e)};found:=false;for _,v:=range p.Messages{if v.Content=="Tell me about radios"{found=true}};if !found||len(p.Messages)>6{t.Fatal("missing bounded older context")}
 out,e:=appsAction(&s,Action{Kind:"marlowe.chat",Text:"Did we discuss radios last time?"});if e!=nil||!strings.Contains(out,"most recently at turn 1"){t.Fatal(out,e)}
 p,e=PlanDialogue(s,"diag","diagnose workstation");if e!=nil||p.Eligible{t.Fatal("diagnostics reached neural route",e)}
 out,e=appsAction(&s,Action{Kind:"marlowe.chat",Text:"diagnose workstation"});if e!=nil||!strings.Contains(out,"simulated resources"){t.Fatal(out,e)}
}
