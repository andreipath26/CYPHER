package engine
import("strings";"testing";"reflect")
func TestAnalysisAndTerminalParity(t *testing.T){
 s:=New("test");s.Session="ACTIVE";e,_:=Open(s,nil);n:=0
 run:=func(a Action)Result{t.Helper();n++;a.ID=fmtID(n);a.Expected=e.Snapshot().Revision;r,err:=e.Dispatch(a);if err!=nil{t.Fatal(a.Kind,err)};return r}
 run(Action{Kind:"file.create",Path:"~/Documents/first record",Text:"a"})
 run(Action{Kind:"file.create",Path:"~/Documents/second",Text:"bc"})
 for _,tc:=range []struct{a Action;cmd string}{
 {Action{Kind:"file.stat",Path:"~/Documents/first record"},`stat "~/Documents/first record"`},
 {Action{Kind:"file.hash",Path:"~/Documents/first record"},`sha256sum "~/Documents/first record"`},
 {Action{Kind:"file.hex",Path:"~/Documents/first record"},`hex "~/Documents/first record"`},
 {Action{Kind:"file.diff",Path:"~/Documents/first record",Target:"~/Documents/second"},`diff "~/Documents/first record" ~/Documents/second`},
 {Action{Kind:"file.concat.hash",Path:"~/Documents/first record",Target:"~/Documents/second"},`sha256sum --concat "~/Documents/first record" ~/Documents/second`},
 {Action{Kind:"file.search",Path:"~/Documents",Target:"name",Text:"first"},`find ~/Documents first`},
 {Action{Kind:"file.grep",Path:"~/Documents/first record",Text:"a"},`grep a "~/Documents/first record"`},
 }{x:=run(tc.a).Output;y:=run(Action{Kind:"terminal.exec",Text:tc.cmd}).Output;if x==""||x!=y{t.Fatalf("parity failed %s: %q != %q",tc.cmd,x,y)}}
 if r:=run(Action{Kind:"terminal.exec",Text:`sha256sum --concat "~/Documents/first record" ~/Documents/second`});r.Output!="ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"{t.Fatal(r.Output)}
 run(Action{Kind:"terminal.exec",Text:`chmod 000 "~/Documents/first record"`})
 if r:=run(Action{Kind:"file.search",Path:Home+"/Documents",Text:"first",Target:"name"});r.Output!=""{t.Fatal("unreadable file leaked")}
 for _,a:=range []Action{{Kind:"file.hex",Path:"~/Documents/first record"},{Kind:"file.stat",Path:"/root/secret"},{Kind:"terminal.exec",Text:"cat /root/secret"},{Kind:"terminal.exec",Text:"ls; uname"},{Kind:"terminal.exec",Text:"cat $(whoami)"},{Kind:"terminal.exec",Text:"cat \"unclosed"},{Kind:"terminal.exec",Text:"cp ~/Documents/second /etc/test"}}{n++;a.ID=fmtID(n);before:=e.Snapshot();a.Expected=before.Revision;if _,err:=e.Dispatch(a);err==nil{t.Fatal("accepted",a)};if !reflect.DeepEqual(before,e.Snapshot()){t.Fatal("rejection mutated state")}}
}
func TestBoundedDiff(t *testing.T){v:=lineDiff("/a","a\nb\nc","/b","a\nx\nb\nc");if !strings.Contains(v,"+ x")||strings.Contains(v,"- b"){t.Fatal(v)};if !strings.Contains(lineDiff("/a",strings.Repeat("x\n",1001),"/b","b"),"limited"){t.Fatal("line limit")}}
