package engine
import("testing";"strings")
func TestEpisodeAndTranscriptRetention(t *testing.T){
 s:=New("test");s.Session="ACTIVE"
 for i:=0;i<1000;i++{q:="hello";if i==0{q="Tell me about radios"};if _,e:=appsAction(&s,Action{Kind:"marlowe.chat",Text:q});e!=nil{t.Fatal(e)}}
 if len(s.Marlowe.Segments)!=16||len(s.Apps.Chat)>200||len(s.Apps.Chat)<169{t.Fatal("retention")}
 s=Clone(s);if e:=Validate(s);e!=nil{t.Fatal(e)}
 r,e:=appsAction(&s,Action{Kind:"marlowe.chat",Text:"Did we discuss radios last time?"});if e!=nil||!strings.Contains(r,"most recently at turn 1"){t.Fatal(r,e)}
 if _,e=appsAction(&s,Action{Kind:"marlowe.clear",Enabled:true});e!=nil{t.Fatal(e)};if len(s.Marlowe.Segments)!=0||len(s.Marlowe.Episodes)!=0{t.Fatal("clear")}
 if e=Validate(s);e!=nil{t.Fatal(e)}
}
