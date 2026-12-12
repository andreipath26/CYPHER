package engine
import("testing";"reflect")
func TestMonacoWorkspacePreset(t *testing.T){
 s:=New("test");s.Session="ACTIVE";e,err:=Open(s,nil);if err!=nil{t.Fatal(err)}
 seq:=0;run:=func(a Action)Result{t.Helper();seq++;a.ID=fmtID(seq);a.Expected=e.Snapshot().Revision;r,err:=e.Dispatch(a);if err!=nil{t.Fatal(a.Kind,err)};return r}
 run(Action{Kind:"mission.offer"});run(Action{Kind:"window.open",App:"editor",Rect:Rect{X:1,Y:1,Width:400,Height:300}})
 run(Action{Kind:"window.workspace",App:"editor",Number:2});before:=e.Snapshot()
 for _,size:=range []Rect{{Width:1672,Height:881},{Width:800,Height:450}}{
 r:=run(Action{Kind:"workspace.monaco",Enabled:true,Rect:size})
 for _,id:=range []string{"files","mail","terminal","monitor","whaxon"}{w,ok:=r.State.Windows[id];if !ok||w.Workspace!=0||w.Rect.X+w.Rect.Width>size.Width||w.Rect.Y+w.Rect.Height>size.Height{t.Fatal(id,w)}}
 if !reflect.DeepEqual(before.Files,r.State.Files)||!reflect.DeepEqual(before.Mission,r.State.Mission)||!reflect.DeepEqual(before.Windows["editor"],r.State.Windows["editor"]){t.Fatal("preset modified unrelated state")}
 }
 if _,err=e.Dispatch(Action{ID:"unconfirmed-preset",Expected:e.Snapshot().Revision,Kind:"workspace.monaco",Rect:Rect{Width:1672,Height:881}});err==nil{t.Fatal("unconfirmed layout accepted")}
}
