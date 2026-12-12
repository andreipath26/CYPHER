package engine

import (
 "bytes"
 "encoding/base64"
 "encoding/json"
 "fmt"
 "image"
 "image/color"
 _ "image/jpeg"
 "image/png"
 "strings"
 "unicode/utf8"
)

type LocalMail struct { ID, From, To, Subject, Body, Folder string; Read bool }
type ChatTurn struct { Player, Reply string }
type AppState struct {
 Mail []LocalMail
 Draft LocalMail
 BrowserHistory []string
 BrowserIndex int
 Bookmarks []string
 Chat []ChatTurn
}
type Site struct { Address, Title, Body string; Links []string }
var localSites = []Site{
 {"bureau.example","Bureau intranet","Local workstation services. Consult the library for documentation.",[]string{"library.example","bulletin.example"}},
 {"library.example","Workstation library","Use File Manager to open records, Document Analysis to compare them, and WHAXON to corroborate observations. Terminal help lists commands.",[]string{"bureau.example"}},
 {"bulletin.example","Internal bulletin","Training workstation available. No active operational contracts.",[]string{"bureau.example","library.example"}},
}
func siteByAddress(a string)(Site,bool){for _,s:=range localSites{if s.Address==a{return s,true}};return Site{},false}
func initialApps()*AppState{return &AppState{
 Mail:[]LocalMail{{ID:"welcome",From:"bureau@bureau.example",To:"operative@bureau.example",Subject:"Workstation activation",Body:"Welcome. Your local workstation is ready. Documentation is available in the Bureau intranet. No operational assignment has been issued.",Folder:"Inbox"}},
 Draft:LocalMail{Folder:"Drafts"},BrowserHistory:[]string{"bureau.example"},BrowserIndex:0,Bookmarks:[]string{"bureau.example"},Chat:[]ChatTurn{},
}}
func initApps(s *State){s.Apps=initialApps()}
func validateApps(s State)error{
 a:=s.Apps;if a==nil{return nil}
 if len(a.Mail)>64||len(a.Chat)>200||len(a.Bookmarks)>16||len(a.BrowserHistory)<1||len(a.BrowserHistory)>64||a.BrowserIndex<0||a.BrowserIndex>=len(a.BrowserHistory){return fmt.Errorf("invalid application limits")}
 seen:=map[string]bool{}
 for _,m:=range a.Mail{if !validID(m.ID)||seen[m.ID]||len(m.Subject)>256||len(m.Body)>8192||!utf8.ValidString(m.Body)||!utf8.ValidString(m.Subject){return fmt.Errorf("invalid mail")};seen[m.ID]=true
 switch m.Folder{case "Inbox","Sent","Archive":default:return fmt.Errorf("invalid mail folder")}
 if m.From!="bureau@bureau.example"&&m.From!="operative@bureau.example"||m.To!="bureau@bureau.example"&&m.To!="operative@bureau.example"{return fmt.Errorf("nonlocal mail")}
 }
 if a.Draft.Folder!="Drafts"||a.Draft.ID!=""||a.Draft.From!=""||a.Draft.To!=""&&a.Draft.To!="bureau@bureau.example"||len(a.Draft.Subject)>256||len(a.Draft.Body)>8192{return fmt.Errorf("invalid draft")}
 for _,p:=range append(append([]string{},a.BrowserHistory...),a.Bookmarks...){if _,ok:=siteByAddress(p);!ok{return fmt.Errorf("unknown local site")}}
 for _,c:=range a.Chat{if len(c.Player)>2048||len(c.Reply)>2048||c.Player==""||c.Reply==""{return fmt.Errorf("invalid dialogue")}}
 return nil
}
func appsAction(s *State,a Action)(string,error){
 if s.Apps==nil{initApps(s)};x:=s.Apps
 switch a.Kind{
 case "mail.list":
  var b strings.Builder;for _,m:=range x.Mail{fmt.Fprintf(&b,"%s [%s] %s: %s\n",m.ID,m.Folder,m.From,m.Subject)};return b.String(),nil
 case "mail.read","mail.archive":
  for i,m:=range x.Mail{if m.ID==a.Target{if a.Kind=="mail.archive"{m.Folder="Archive";x.Mail[i]=m;return "",nil};m.Read=true;x.Mail[i]=m;return m.Subject+"\nFrom: "+m.From+"\n\n"+m.Body,nil}};return "",fmt.Errorf("unknown message")
 case "mail.draft":
  if a.Target!="bureau@bureau.example"||len(a.Path)>256||len(a.Text)>8192{return "",fmt.Errorf("only the local Bureau address is available")}
  x.Draft=LocalMail{To:a.Target,Subject:a.Path,Body:a.Text,Folder:"Drafts"};return "Draft saved.",nil
 case "mail.send":
  if !a.Enabled||x.Draft.To!="bureau@bureau.example"||strings.TrimSpace(x.Draft.Subject)==""||strings.TrimSpace(x.Draft.Body)==""||len(x.Mail)>=64{return "",fmt.Errorf("complete draft, capacity and confirmation required")}
  m:=x.Draft;m.ID=a.ID;m.From="operative@bureau.example";m.Folder="Sent";m.Read=true;x.Mail=append(x.Mail,m);x.Draft=LocalMail{Folder:"Drafts"};return "Message filed in simulated Sent folder. No external delivery.",nil
 case "browser.search":
  if len(a.Text)>256{return "",fmt.Errorf("query too long")};q:=strings.ToLower(a.Text);var out []Site;for _,site:=range localSites{if strings.Contains(strings.ToLower(site.Address+" "+site.Title+" "+site.Body),q){out=append(out,site)}};b,_:=json.Marshal(out);return string(b),nil
 case "browser.go":
  if _,ok:=siteByAddress(a.Target);!ok{return "",fmt.Errorf("address not in offline site registry")}
  h:=append([]string{},x.BrowserHistory[:x.BrowserIndex+1]...);h=append(h,a.Target);if len(h)>64{h=h[len(h)-64:]};x.BrowserHistory=h;x.BrowserIndex=len(h)-1
 case "browser.back":if x.BrowserIndex>0{x.BrowserIndex--}
 case "browser.forward":if x.BrowserIndex+1<len(x.BrowserHistory){x.BrowserIndex++}
 case "browser.bookmark":
  p:=x.BrowserHistory[x.BrowserIndex];for i,v:=range x.Bookmarks{if v==p{x.Bookmarks=append(x.Bookmarks[:i],x.Bookmarks[i+1:]...);return "Bookmark removed.",nil}};if len(x.Bookmarks)>=16{return "",fmt.Errorf("bookmark limit")};x.Bookmarks=append(x.Bookmarks,p);return "Bookmarked.",nil
 case "browser.page":
 case "marlowe.chat":
  q:=strings.TrimSpace(a.Text);if q==""||len(q)>2048{return "",fmt.Errorf("enter a message of 1–2048 bytes")}
  reply:=marloweReply(q,len(x.Chat));x.Chat=append(x.Chat,ChatTurn{q,reply});if len(x.Chat)>200{x.Chat=x.Chat[len(x.Chat)-200:]};return reply,nil
 case "marlowe.clear":
  if !a.Enabled{return "",fmt.Errorf("confirmation required")};x.Chat=[]ChatTurn{};return "",nil
 default:return "",fmt.Errorf("unknown application action")
 }
 page,_:=siteByAddress(x.BrowserHistory[x.BrowserIndex]);b,_:=json.Marshal(page);return string(b),nil
}
// G03 interface fixture only; the full character/dialogue engine is G05.
func marloweReply(q string,n int)string{
 q=strings.ToLower(q)
 switch{case strings.Contains(q,"help"):return "Start with the file manager, or type help in the terminal. The machinery is there to assist you, not impress you."
 case strings.Contains(q,"radio"):return "I restore old radios. Unlike most equipment supplied by the Bureau, they have the decency to be repairable."
 case strings.Contains(q,"hello")||strings.Contains(q,"hi ")||q=="hi":return "Hello, operative. The workstation appears to have survived your arrival."
 case strings.Contains(q,"mission")||strings.Contains(q,"contract"):return "No operation has been issued yet. The formal briefing will arrive by mail."
 }
 replies:=[]string{"I'm listening. What would you like to discuss?","An interesting thought. Elaborate, if you would.","I haven't enough information to give you a useful answer to that."};return replies[n%len(replies)]
}
const PhotoPath="/opt/bureau/workstation-sample.png"
func seedPhoto(s *State){
 if _,ok:=s.Files[PhotoPath];ok{return}
 img:=image.NewRGBA(image.Rect(0,0,320,180))
 for y:=0;y<180;y++{for x:=0;x<320;x++{c:=color.RGBA{20,37,54,255};if y>100{c=color.RGBA{38,62,70,255}};if x>35&&x<285&&y>35&&y<120{c=color.RGBA{75,90,100,255};if x%34<12&&y%27<12{c=color.RGBA{196,182,134,255}}};img.SetRGBA(x,y,c)}}
 var b bytes.Buffer;_ = png.Encode(&b,img);s.Files[PhotoPath]=Node{Owner:"root",Mode:0444,Text:"data:image/png;base64,"+base64.StdEncoding.EncodeToString(b.Bytes())}
}
func photo(s *State,a Action)(string,error){
 p,e:=Resolve(s.CWD,a.Path);if e!=nil{return "",e};n,e:=Read(*s,p);if e!=nil||n.Directory{return "",fmt.Errorf("image inaccessible")}
 for _,prefix:=range []string{"data:image/png;base64,","data:image/jpeg;base64,"}{if strings.HasPrefix(n.Text,prefix){
  raw,e:=base64.StdEncoding.Strict().DecodeString(strings.TrimPrefix(n.Text,prefix));if e!=nil||len(raw)>150000{return "",fmt.Errorf("invalid image payload")}
  cfg,format,e:=image.DecodeConfig(bytes.NewReader(raw));if e!=nil||cfg.Width<1||cfg.Height<1||cfg.Width>2048||cfg.Height>2048||format!="png"&&format!="jpeg"||!strings.HasPrefix(prefix,"data:image/"+format+";"){return "",fmt.Errorf("invalid image format or dimensions")}
  if _,_,e=image.Decode(bytes.NewReader(raw));e!=nil{return "",fmt.Errorf("damaged image")};observe(s,p,n);return n.Text,nil
 }}
 return "",fmt.Errorf("supported virtual image format: PNG or JPEG")
}
