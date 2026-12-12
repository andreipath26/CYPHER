package engine

import (
 "archive/zip"
 "bytes"
 "encoding/base64"
 "encoding/json"
 "fmt"
 "io"
 "regexp"
 "strconv"
 "strings"
)

const maxPack = 128 << 10
type Skin struct {
 Background string
 Panel string
 Accent string
 Foreground string
}
type PackManifest struct {
 ID string
 Version string
 Author string
 License string
 Description string
 API int
 Kind string
 PayloadSHA256 string
}
type SkinPackage struct { Manifest PackManifest; Skin Skin; Digest string }
type InstalledSkin struct { Current SkinPackage; Previous *SkinPackage; Enabled bool }
type AddonState struct { Installed map[string]InstalledSkin; Active string }

var packageID=regexp.MustCompile("^[a-z][a-z0-9-]{0,30}[.][a-z][a-z0-9-]{0,30}$")
var rgb=regexp.MustCompile("^#[0-9a-fA-F]{6}$")
func versionParts(v string)([3]int,bool){var out [3]int;parts:=strings.Split(v,".");if len(parts)!=3{return out,false};for i,p:=range parts{n,e:=strconv.Atoi(p);if e!=nil||n<0||n>9999||strconv.Itoa(n)!=p{return out,false};out[i]=n};return out,true}
func newer(a,b string)bool{x,ok:=versionParts(a);y,ok2:=versionParts(b);if !ok||!ok2{return false};for i:=range x{if x[i]!=y[i]{return x[i]>y[i]}};return false}
func validSkin(s Skin)bool{return rgb.MatchString(s.Background)&&rgb.MatchString(s.Panel)&&rgb.MatchString(s.Accent)&&rgb.MatchString(s.Foreground)}
func skinDigest(m PackManifest,s Skin)string{b,_:=json.Marshal(struct{Manifest PackManifest; Skin Skin}{m,s});return caseDigest(b)}
func validPack(p SkinPackage)bool{
 m:=p.Manifest;_,v:=versionParts(m.Version);b,_:=json.Marshal(p.Skin)
 return packageID.MatchString(m.ID)&&!strings.HasPrefix(m.ID,"cypher.")&&v&&m.API==1&&m.Kind=="theme"&&strings.TrimSpace(m.Author)!=""&&len(m.Author)<=128&&strings.TrimSpace(m.License)!=""&&len(m.License)<=128&&len(m.Description)<=1024&&m.PayloadSHA256==caseDigest(b)&&validSkin(p.Skin)&&p.Digest==skinDigest(m,p.Skin)
}
// Accept only canonical JSON objects with exact fields, no duplicate keys or unknown fields.
func exactObject(raw []byte,keys []string,out any)error{
 d:=json.NewDecoder(bytes.NewReader(raw));token,e:=d.Token();if e!=nil||token!=json.Delim('{'){return fmt.Errorf("expected JSON object")}
 allowed:=map[string]bool{};for _,k:=range keys{allowed[k]=true}
 seen:=map[string]bool{};for d.More(){t,e:=d.Token();k,ok:=t.(string);if e!=nil||!ok||!allowed[k]||seen[k]{return fmt.Errorf("invalid or duplicate field")};seen[k]=true;var value json.RawMessage;if e=d.Decode(&value);e!=nil{return e};if len(value)==0||bytes.Equal(bytes.TrimSpace(value),[]byte("null")){return fmt.Errorf("null value")}}
 if _,e=d.Token();e!=nil{return e};if _,e=d.Token();e!=io.EOF{return fmt.Errorf("trailing JSON")};if len(seen)!=len(keys){return fmt.Errorf("missing fields")};return json.Unmarshal(raw,out)
}
func readPackage(encoded string)(SkinPackage,error){
 var p SkinPackage
 b,e:=base64.StdEncoding.Strict().DecodeString(encoded);if e!=nil||len(b)==0||len(b)>maxPack{return p,fmt.Errorf("invalid or oversized package")}
 z,e:=zip.NewReader(bytes.NewReader(b),int64(len(b)));if e!=nil||len(z.File)!=2{return p,fmt.Errorf("package must contain manifest.json and theme.json only")}
 entries:=map[string][]byte{}
 for _,f:=range z.File{if f.Name!="manifest.json"&&f.Name!="theme.json"||f.FileInfo().IsDir()||!f.Mode().IsRegular()||f.UncompressedSize64>16384{return p,fmt.Errorf("invalid archive entry")};if _,ok:=entries[f.Name];ok{return p,fmt.Errorf("duplicate archive entry")}
  r,e:=f.Open();if e!=nil{return p,e};data,e:=io.ReadAll(io.LimitReader(r,16385));_ = r.Close();if e!=nil||len(data)>16384{return p,fmt.Errorf("invalid archive payload")};entries[f.Name]=data
 }
 if e=exactObject(entries["manifest.json"],[]string{"ID","Version","Author","License","Description","API","Kind","PayloadSHA256"},&p.Manifest);e!=nil{return p,e}
 if e=exactObject(entries["theme.json"],[]string{"Background","Panel","Accent","Foreground"},&p.Skin);e!=nil{return p,e}
 // Canonical payload digest is over fixed-field JSON, not ZIP metadata or whitespace.
 p.Digest=skinDigest(p.Manifest,p.Skin)
 if !validPack(p){return SkinPackage{},fmt.Errorf("unsupported theme manifest, digest, or color token")}
 return p,nil
}
func validateAddons(s State)error{
 a:=s.Addons;if a==nil{return nil}
 if a.Installed==nil||len(a.Installed)>32{return fmt.Errorf("invalid package registry")}
 for id,p:=range a.Installed{if id!=p.Current.Manifest.ID||!validPack(p.Current)||p.Previous!=nil&&(!validPack(*p.Previous)||p.Previous.Manifest.ID!=id||p.Previous.Digest==p.Current.Digest){return fmt.Errorf("invalid pinned package")}}
 if a.Active!=""{p,ok:=a.Installed[a.Active];if !ok||!p.Enabled{return fmt.Errorf("invalid active theme")}}
 return nil
}
func addonAction(s *State,a Action)(string,error){
 if s.Addons==nil{s.Addons=&AddonState{Installed:map[string]InstalledSkin{}}};x:=s.Addons
 switch a.Kind{
 case "addon.inspect","addon.install":
  p,e:=readPackage(a.Text);if e!=nil{return "",e};id:=p.Manifest.ID
  if a.Kind=="addon.inspect"{b,_:=json.Marshal(p);return string(b),nil}
  if !a.Enabled||a.Target!=p.Digest{return "",fmt.Errorf("review the exact package and confirm installation")}
  previous,exists:=x.Installed[id];if exists{if !newer(p.Manifest.Version,previous.Current.Manifest.Version){return "",fmt.Errorf("update requires a newer version")};old:=previous.Current;x.Installed[id]=InstalledSkin{p,&old,previous.Enabled}}else{if len(x.Installed)>=32{return "",fmt.Errorf("package limit")};x.Installed[id]=InstalledSkin{Current:p}}
  return "Package installed. Enable and activate it explicitly.",nil
 case "addon.example":return examplePackage()
 case "addon.list":b,_:=json.Marshal(x);return string(b),nil
 case "addon.activate","addon.disable","addon.remove","addon.rollback":
  if !a.Enabled{return "",fmt.Errorf("explicit confirmation required")};p,ok:=x.Installed[a.Target];if !ok{return "",fmt.Errorf("unknown installed package")}
  switch a.Kind{
  case "addon.activate":p.Enabled=true;x.Installed[a.Target]=p;x.Active=a.Target
  case "addon.disable":p.Enabled=false;x.Installed[a.Target]=p;if x.Active==a.Target{x.Active=""}
  case "addon.remove":delete(x.Installed,a.Target);if x.Active==a.Target{x.Active=""}
  case "addon.rollback":if p.Previous==nil{return "",fmt.Errorf("no previous version")};old:=p.Current;p.Current=*p.Previous;p.Previous=&old;x.Installed[a.Target]=p
  };return "Package action complete.",nil
 case "addon.stock":x.Active="";return "Stock theme restored.",nil
 }
 return "",fmt.Errorf("unknown package action")
}

func examplePackage()(string,error){
 skin:=Skin{"#172636","#223448","#7dc5c7","#f2f4f8"}
 payload,_:=json.Marshal(skin);m:=PackManifest{"example.harbor","1.0.0","CYPHER example","CC0-1.0","Declarative harbor palette for the virtual desktop.",1,"theme",caseDigest(payload)};manifest,_:=json.Marshal(m)
 var b bytes.Buffer;z:=zip.NewWriter(&b)
 for _,entry:=range []struct{name string;data []byte}{{"manifest.json",manifest},{"theme.json",payload}}{w,e:=z.Create(entry.name);if e!=nil{return "",e};if _,e=w.Write(entry.data);e!=nil{return "",e}}
 if e:=z.Close();e!=nil{return "",e};return base64.StdEncoding.EncodeToString(b.Bytes()),nil
}
