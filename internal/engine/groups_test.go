package engine
import("testing";"reflect")
func TestGroupPermissions(t *testing.T){
 s:=New("test");s.Session="ACTIVE"
 s.Files["/opt/bureau/group.txt"]=Node{Owner:"root",Group:"bureau",Mode:0640,Text:"shared"}
 s.Files["/opt/bureau/private.txt"]=Node{Owner:"root",Group:"root",Mode:0640,Text:"private"}
 e,err:=Open(s,nil);if err!=nil{t.Fatal(err)}
 seq:=0;run:=func(a Action,ok bool){t.Helper();seq++;a.ID=fmtID(seq);before:=e.Snapshot();a.Expected=before.Revision;_,err:=e.Dispatch(a);if (err==nil)!=ok{t.Fatal(a.Kind,err)};if !ok&&!reflect.DeepEqual(before,e.Snapshot()){t.Fatal("rejection mutated state")}}
 run(Action{Kind:"file.read",Path:"/opt/bureau/group.txt"},true)
 run(Action{Kind:"file.read",Path:"/opt/bureau/private.txt"},false)
 run(Action{Kind:"file.chgrp",Path:"/opt/bureau/private.txt",Text:"bureau"},false)
 run(Action{Kind:"file.create",Path:Home+"/Documents/group",Text:"test"},true)
 run(Action{Kind:"terminal.exec",Text:"chgrp bureau ~/Documents/group"},true)
 if e.Snapshot().Files[Home+"/Documents/group"].Group!="bureau"{t.Fatal("group not set")}
 run(Action{Kind:"file.chgrp",Path:Home+"/Documents/group",Text:"root"},false)
}
