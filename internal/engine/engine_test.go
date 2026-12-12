package engine
import("encoding/json";"errors";"reflect";"sync";"testing")
func TestWorkstation(t *testing.T){
 e,err:=Open(New("test"),nil);if err!=nil{t.Fatal(err)}
 seq:=0;run:=func(kind string,edit func(*Action))Result{t.Helper();seq++;a:=Action{ID:fmtID(seq),Expected:e.Snapshot().Revision,Kind:kind};if edit!=nil{edit(&a)};r,err:=e.Dispatch(a);if err!=nil{t.Fatal(kind,err)};return r}
 run("boot",nil);run("login",nil)
 run("file.mkdir",func(a *Action){a.Path="~/Documents/lab"})
 run("file.write",func(a *Action){a.Path="~/Documents/lab/notes";a.Text="hello"})
 if r:=run("file.read",func(a *Action){a.Path="~/Documents/lab/notes"});r.Output!="hello"{t.Fatal(r.Output)}
 run("file.move",func(a *Action){a.Path="~/Documents/lab";a.Target="~/Documents/archive"})
 r:=run("file.trash",func(a *Action){a.Path="~/Documents/archive"});var id string;for k:=range r.State.Trash{id=k}
 run("trash.restore",func(a *Action){a.Target=id})
 run("window.open",func(a *Action){a.App="files";a.Rect=Rect{10,10,600,400}})
 run("window.maximize",func(a *Action){a.App="files";a.Rect=Rect{0,0,1000,700}})
 run("window.maximize",func(a *Action){a.App="files"})
 if e.Snapshot().Windows["files"].Rect!=(Rect{10,10,600,400}){t.Fatal("restore")}
 run("workspace",func(a *Action){a.Number=2});run("window.open",func(a *Action){a.App="terminal";a.Rect=Rect{0,0,500,300}})
 run("schedule.notice",func(a *Action){a.DeltaMS=10;a.Text="ready"});run("tick",func(a *Action){a.DeltaMS=10})
 if e.Snapshot().Notices[len(e.Snapshot().Notices)-1].Text!="ready"{t.Fatal("clock")}
 run("lock",nil);run("unlock",nil);run("shutdown",nil);run("boot",nil);run("login",nil)
 if e.Snapshot().Files[Home+"/Documents/archive/notes"].Text!="hello"{t.Fatal("lost file")}
}
func fmtID(n int)string{b,_:=json.Marshal(n);return "a-"+string(b)}
func TestAtomicityAndIsolation(t *testing.T){
 s:=New("test");s.Session="ACTIVE";e,err:=Open(s,nil);if err!=nil{t.Fatal(err)}
 for i,a:=range []Action{{Kind:"file.write",Path:"../../etc/passwd",Text:"bad"},{Kind:"file.read",Path:"/root/secret"},{Kind:"file.write",Path:"C:\\Windows\\x"},{Kind:"file.write",Path:"/etc/os-release"},{Kind:"run",Text:"uname"},{Kind:"window.open",App:"unknown"},{Kind:"file.trash",Path:Home}}{a.ID=fmtID(i);before:=e.Snapshot();if _,err=e.Dispatch(a);err==nil{t.Fatal("accepted",a)};if !reflect.DeepEqual(before,e.Snapshot()){t.Fatal("mutated")}}
 a:=Action{ID:"one",Kind:"file.write",Path:"~/Documents/a",Text:"safe"};r,err:=e.Dispatch(a);if err!=nil{t.Fatal(err)};r.State.Files["/"]=Node{};if !e.Snapshot().Files["/"].Directory{t.Fatal("snapshot alias")}
 dup,err:=e.Dispatch(a);if err!=nil||!dup.Duplicate||dup.State.Revision!=1{t.Fatal("duplicate",err)}
 a.Text="changed";if _,err=e.Dispatch(a);err==nil{t.Fatal("ID reuse")}
 failed,_:=Open(s,func(State)error{return errors.New("disk full")});a.ID="two";if _,err=failed.Dispatch(a);err==nil||failed.Snapshot().Revision!=0{t.Fatal("failed commit")}
}
func TestConcurrentRevisionAndReplay(t *testing.T){
 s:=New("test");s.Session="ACTIVE";e,_:=Open(s,nil);var wg sync.WaitGroup;results:=make(chan bool,2)
 for _,id:=range []string{"x","y"}{wg.Add(1);go func(id string){defer wg.Done();_,err:=e.Dispatch(Action{ID:id,Kind:"settings.sound",Enabled:false});results<-err==nil}(id)};wg.Wait();close(results);count:=0;for ok:=range results{if ok{count++}};if count!=1{t.Fatal("lost revision check")}
 a,_:=Open(s,nil);b,_:=Open(s,nil);for _,e:=range []*Engine{a,b}{for _,action:=range []Action{{ID:"x",Kind:"settings.theme",Text:"contrast"},{ID:"y",Expected:1,Kind:"tick",DeltaMS:100}}{if _,err:=e.Dispatch(action);err!=nil{t.Fatal(err)}}};if !reflect.DeepEqual(a.Snapshot(),b.Snapshot()){t.Fatal("nondeterministic")}
}

func TestCopyPermissionsAndCreate(t *testing.T){
 s:=New("test");s.Session="ACTIVE";e,err:=Open(s,nil);if err!=nil{t.Fatal(err)}
 seq:=0;run:=func(a Action,ok bool){t.Helper();seq++;a.ID=fmtID(seq);a.Expected=e.Snapshot().Revision;before:=e.Snapshot();_,err:=e.Dispatch(a);if (err==nil)!=ok{t.Fatalf("%s: %v",a.Kind,err)};if !ok&&!reflect.DeepEqual(before,e.Snapshot()){t.Fatal("failed action changed state")}}
 run(Action{Kind:"file.create",Path:"~/Documents/new",Text:"keep"},true)
 run(Action{Kind:"file.create",Path:"~/Documents/new"},false)
 run(Action{Kind:"file.copy",Path:"~/Documents/new",Target:"~/Documents/copy"},true)
 if e.Snapshot().Files[Home+"/Documents/copy"].Text!="keep"{t.Fatal("copy lost content")}
 run(Action{Kind:"file.chmod",Path:"~/Documents/copy",Number:0},true)
 run(Action{Kind:"file.read",Path:"~/Documents/copy"},false)
 run(Action{Kind:"file.copy",Path:"~/Documents/copy",Target:"~/Documents/no"},false)
 run(Action{Kind:"file.chmod",Path:"~/Documents/copy",Number:0600},true)
 run(Action{Kind:"file.copy",Path:"/root",Target:"~/Documents/no"},false)
 run(Action{Kind:"file.chmod",Path:"/etc/os-release",Number:0777},false)
}
func TestLockedReplay(t *testing.T){s:=New("test");s.Session="ACTIVE";e,_:=Open(s,nil);a:=Action{ID:"read",Kind:"file.read",Path:"~/Documents/Welcome.txt"};r,err:=e.Dispatch(a);if err!=nil||r.Output==""{t.Fatal(err)};if _,err=e.Dispatch(Action{ID:"lock",Expected:1,Kind:"lock"});err!=nil{t.Fatal(err)};r,err=e.Dispatch(a);if err!=nil||!r.Duplicate||r.Output!=""{t.Fatal("locked replay exposed content",err)}}
