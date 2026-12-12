package engine
import("testing";"strings";"reflect")
func TestLocalApps(t *testing.T){
 s:=New("test");s.Session="ACTIVE";e,err:=Open(s,nil);if err!=nil{t.Fatal(err)}
 seq:=0;run:=func(a Action,ok bool)Result{t.Helper();seq++;a.ID=fmtID(seq);before:=e.Snapshot();a.Expected=before.Revision;r,err:=e.Dispatch(a);if (err==nil)!=ok{t.Fatal(a.Kind,err)};if !ok&&!reflect.DeepEqual(before,e.Snapshot()){t.Fatal("failed action changed state")};return r}
 if r:=run(Action{Kind:"photo.open",Path:PhotoPath},true);!strings.HasPrefix(r.Output,"data:image/png;base64,"){t.Fatal("no image")}
 run(Action{Kind:"photo.open",Path:"/root/secret"},false)
 run(Action{Kind:"browser.go",Target:"https://example.com"},false)
 run(Action{Kind:"browser.go",Target:"library.example"},true);run(Action{Kind:"browser.back"},true);run(Action{Kind:"browser.forward"},true)
 if e.Snapshot().Apps.BrowserHistory[e.Snapshot().Apps.BrowserIndex]!="library.example"{t.Fatal("history")}
 run(Action{Kind:"browser.bookmark"},true)
 run(Action{Kind:"mail.read",Target:"welcome"},true)
 run(Action{Kind:"mail.draft",Target:"real@example.org",Path:"x",Text:"y"},false)
 run(Action{Kind:"terminal.exec",Text:"mail draft bureau@bureau.example \"Subject\" \"Body\""},true)
 run(Action{Kind:"mail.send"},false);run(Action{Kind:"mail.send",Enabled:true},true)
 if e.Snapshot().Apps.Mail[1].Folder!="Sent"{t.Fatal("mail")}
 run(Action{Kind:"terminal.exec",Text:"marlowe hello"},true)
 if len(e.Snapshot().Apps.Chat)!=1{t.Fatal("chat")}
 run(Action{Kind:"marlowe.clear"},false);run(Action{Kind:"marlowe.clear",Enabled:true},true)
 run(Action{Kind:"lock"},true);run(Action{Kind:"marlowe.chat",Text:"hello"},false)
}
