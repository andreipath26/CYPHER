package engine
import("testing";"strings")
func TestUtilitiesAndExample(t *testing.T){
 s:=New("test");s.Session="ACTIVE";e,err:=Open(s,nil);if err!=nil{t.Fatal(err)}
 seq:=0;run:=func(a Action)Result{t.Helper();seq++;a.ID=fmtID(seq);a.Expected=e.Snapshot().Revision;r,err:=e.Dispatch(a);if err!=nil{t.Fatal(a.Kind,err)};return r}
 run(Action{Kind:"file.write",Path:Home+"/Documents/lines",Text:"one\ntwo\nthree\n"})
 if r:=run(Action{Kind:"terminal.exec",Text:"head -n 2 ~/Documents/lines"});r.Output!="one\ntwo"{t.Fatal(r.Output)}
 if r:=run(Action{Kind:"terminal.exec",Text:"tail -n 1 ~/Documents/lines"});r.Output!="three"{t.Fatal(r.Output)}
 if r:=run(Action{Kind:"terminal.exec",Text:"tree ~/Documents"});!strings.Contains(r.Output,"/lines"){t.Fatal(r.Output)}
 if r:=run(Action{Kind:"terminal.exec",Text:"man head"});!strings.Contains(r.Output,"default 10"){t.Fatal(r.Output)}
 r:=run(Action{Kind:"addon.example"});p,err:=readPackage(r.Output);if err!=nil{t.Fatal(err)}
 run(Action{Kind:"addon.install",Text:r.Output,Target:p.Digest,Enabled:true});if e.Snapshot().Addons.Installed[p.Manifest.ID].Current.Digest!=p.Digest{t.Fatal("example not installed")}
}
