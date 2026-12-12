package engine
import("archive/zip";"bytes";"encoding/base64";"encoding/json";"testing";"reflect")
func fixturePack(t *testing.T,version string,extra bool)string{
 t.Helper();skin:=Skin{"#112233","#223344","#55aacc","#eeeeee"};payload,_:=json.Marshal(skin);m:=PackManifest{"example.night",version,"Example","CC0-1.0","Test skin",1,"theme",caseDigest(payload)};manifest,_:=json.Marshal(m)
 var b bytes.Buffer;z:=zip.NewWriter(&b);for _,entry:=range []struct{name string;data []byte}{{"manifest.json",manifest},{"theme.json",payload}}{w,e:=z.Create(entry.name);if e!=nil{t.Fatal(e)};if _,e=w.Write(entry.data);e!=nil{t.Fatal(e)}};if extra{w,_:=z.Create("../escape");_,_=w.Write([]byte("bad"))};if e:=z.Close();e!=nil{t.Fatal(e)};return base64.StdEncoding.EncodeToString(b.Bytes())
}
func TestAddonLifecycle(t *testing.T){
 s:=New("test");s.Session="ACTIVE";e,err:=Open(s,nil);if err!=nil{t.Fatal(err)}
 seq:=0;run:=func(a Action,ok bool)Result{t.Helper();seq++;a.ID=fmtID(seq);before:=e.Snapshot();a.Expected=before.Revision;r,err:=e.Dispatch(a);if (err==nil)!=ok{t.Fatal(a.Kind,err)};if !ok&&!reflect.DeepEqual(before,e.Snapshot()){t.Fatal("failed action changed state")};return r}
 v1:=fixturePack(t,"1.0.0",false);p,err:=readPackage(v1);if err!=nil{t.Fatal(err)}
 run(Action{Kind:"addon.inspect",Text:fixturePack(t,"1.0.0",true)},false)
 run(Action{Kind:"addon.inspect",Text:v1},true)
 run(Action{Kind:"addon.install",Text:v1,Target:p.Digest},false)
 run(Action{Kind:"addon.install",Text:v1,Target:"wrong",Enabled:true},false)
 run(Action{Kind:"addon.install",Text:v1,Target:p.Digest,Enabled:true},true)
 run(Action{Kind:"addon.activate",Target:p.Manifest.ID,Enabled:true},true)
 if e.Snapshot().Addons.Active!=p.Manifest.ID{t.Fatal("active")}
 v2:=fixturePack(t,"1.1.0",false);q,_:=readPackage(v2)
 run(Action{Kind:"addon.install",Text:v2,Target:q.Digest,Enabled:true},true)
 run(Action{Kind:"addon.rollback",Target:p.Manifest.ID,Enabled:true},true)
 if e.Snapshot().Addons.Installed[p.Manifest.ID].Current.Digest!=p.Digest{t.Fatal("rollback")}
 run(Action{Kind:"addon.disable",Target:p.Manifest.ID,Enabled:true},true)
 run(Action{Kind:"addon.remove",Target:p.Manifest.ID,Enabled:true},true)
 if len(e.Snapshot().Addons.Installed)!=0||e.Snapshot().Addons.Active!=""{t.Fatal("remove")}
}
func TestPackageRejectsBadFields(t *testing.T){var s Skin;if exactObject([]byte("{\"Background\":\"#111111\",\"Background\":\"#222222\",\"Panel\":\"#111111\",\"Accent\":\"#111111\",\"Foreground\":\"#eeeeee\"}"),[]string{"Background","Panel","Accent","Foreground"},&s)==nil{t.Fatal("duplicate key")};if validSkin(Skin{"url(https://example.com)","#111111","#111111","#eeeeee"}){t.Fatal("CSS injection")}}
