package engine

import("fmt";"strings";"sort";"math";"unicode/utf8")

type ContactDef struct{ ID,Name,Codename,Location,Role string }
var contacts=[]ContactDef{
 {"vance","Dr. Elias Vance","THE PROFILER","Washington D.C.","Independent forensic consultant"},
 {"shaw","Margot Shaw","THE CONSULTANT","Auckland","Retired detective and field contact"},
 {"ruiz","Inspector Mateo Ruiz","THE FIXER","Barcelona","Transactional fictional police contact"},
}
func contactDef(id string)(ContactDef,bool){for _,d:=range contacts{if d.ID==id{return d,true}};return ContactDef{},false}
type ContactState struct{ Status,StatusReason string `json:",omitempty"`; StatusMS int64 `json:",omitempty"`; Respect,Trust,Familiarity,Tension,Debt int; NextSequence uint64; Messages []ContactMessage; ConsultedAttempt string `json:",omitempty"`; ReactionMask uint8 `json:",omitempty"` }
type ContactMessage struct{ Sequence uint64; TimeMS int64; Sender,Text,Source string }
type WorldEvent struct{ ID,Kind,Contact,Text string; Due int64 }
type LedgerEntry struct{ ID,Reason string; TimeMS int64; Amount int }
type Favor struct{ ID,Contact,Description,Status string; Cost int; Expires int64 }
type Bulletin struct{ ID,Title,Body string; TimeMS int64 }
type MailAttachment struct{ ID,Name,Text,Digest string }
type WorldState struct{
 Version int
 Contacts map[string]ContactState
 Events []WorldEvent
 Delivered map[string]bool
 Ledger []LedgerEntry
 Balance int
 Favors []Favor
 News []Bulletin
 Attachments map[string][]MailAttachment
}
const worldEpoch int64=0
func newWorld(s State)*WorldState{
 w:=&WorldState{Version:1,Contacts:map[string]ContactState{},Delivered:map[string]bool{},Balance:1000,Attachments:map[string][]MailAttachment{},Ledger:[]LedgerEntry{{"opening","Initial fictional workstation allowance",s.TimeMS,1000}},News:[]Bulletin{{"initial","Bureau training bulletin","Local workstation activation completed. No campaign operations have been issued.",s.TimeMS}}}
 for _,d:=range contacts{w.Contacts[d.ID]=ContactState{Respect:25,Trust:20}}
 if s.TimeMS<=math.MaxInt64-120000{w.Events=append(w.Events,WorldEvent{"intro-mail","mail","","Technical reference note available.",s.TimeMS+30000},WorldEvent{"intro-news","news","","Training library adds a source-provenance guide.",s.TimeMS+90000})}
 return w
}
func ensureWorld(s *State)*WorldState{if s.World==nil{s.World=newWorld(*s)};return s.World}
func contactAvailable(s State,id string)bool{
 // Availability follows virtual time, not the user's location or real time.
 // Each independent asset has a predictable short off-duty interval.
 if s.World!=nil&&sourceClosed(s.World.Contacts[id]){return false};minutes:=s.TimeMS/60000;switch id{case "vance":return minutes%12<10;case "shaw":return (minutes+2)%12<10;case "ruiz":return (minutes+4)%12<10};return false
}
type PublicContact struct{ ContactDef; Available bool; State ContactState }
func publicContacts(s State)[]PublicContact{out:=[]PublicContact{};if s.World==nil{return out};for _,d:=range contacts{out=append(out,PublicContact{d,contactAvailable(s,d.ID),s.World.Contacts[d.ID]})};return out}
func appendContact(s *State,id,sender,q,source string){
 w:=ensureWorld(s);c:=w.Contacts[id];if c.NextSequence==math.MaxUint64{return};c.NextSequence++;c.Messages=append(c.Messages,ContactMessage{c.NextSequence,s.TimeMS,sender,q,source});if len(c.Messages)>80{c.Messages=c.Messages[len(c.Messages)-80:]};w.Contacts[id]=c
}
func replyContact(s State,id,q string)string{
 t:=" "+strings.Join(words(q)," ")+" ";if sensitiveTopic(q){switch id{case "vance":return "I can't establish that from the material available to me. I won't turn speculation into a profile.";case "shaw":return "If you've got a record, show me the record. I'm not discussing someone else's sealed files.";case "ruiz":return "That is not part of our arrangement. Ask about the records you are entitled to see."}}
 if reply:=contactSourceFollowUp(s,id,q);reply!=""{return reply}
 switch id{
 case "vance":
  if strings.Contains(t," ignored your advice ")||strings.Contains(t," ignore your advice "){return "You are entitled to make your own judgment. I hope I am wrong; keep the distinction between observation and inference."}
  if strings.Contains(t," tired ")||strings.Contains(t," exhausted "){return "You do not need to resolve everything in one sitting. The records will still be there when you return."}
  if strings.Contains(t," thank you "){return "You are welcome. Treat the next source with the same care."}
  if strings.Contains(t," motive ")||strings.Contains(t," pattern ")||strings.Contains(t," timing "){return "Separate observed behavior from inferred motive. Compare timing and independent records. There may be several explanations; a profile is not proof."}
  if strings.Contains(t," evidence ")||strings.Contains(t," source "){return "Tell me where the information came from. A witness's confidence is not the same as reliability."}
  return "I'm listening. Start with what you observed rather than what you think it means."
 case "shaw":
  if strings.Contains(t," ignored your advice ")||strings.Contains(t," ignore your advice "){return "Fine. Your decision. Just make sure you can defend it when someone asks."}
  if strings.Contains(t," stuck ")||strings.Contains(t," errors "){return "Stop running through the same theory. Write down what you actually know and start there."}
  if strings.Contains(t," thank you "){return "Not bad, desk jockey. Now keep your notes straight."}
  if strings.Contains(t," bakery ")||strings.Contains(t," bread "){return "The bread's doing rather well. It has the advantage of not requiring a committee to establish what happened."}
  if strings.Contains(t," evidence ")||strings.Contains(t," report ")||strings.Contains(t," witness "){return "Read the original account before the official summary. What does the witness actually say, and what has someone added?"}
  return "Right. What's the simplest thing you know for certain? We'll work outwards from there."
 case "ruiz":
  if strings.Contains(t," ignored your advice ")||strings.Contains(t," ignore your advice "){return "Your choice. I would be careful about which promises you make and which records you trust."}
  if strings.Contains(t," stuck ")||strings.Contains(t," errors "){return "Ask whose interests the official version serves. Then check the records, not my reputation."}
  if strings.Contains(t," thank you "){return "Courtesy is inexpensive. Reliability is worth rather more."}
  if strings.Contains(t," favor ")||strings.Contains(t," favour ")||strings.Contains(t," access "){return "A favor needs clear terms. Check the offers panel; I won't alter your authorized scope through conversation."}
  if strings.Contains(t," evidence ")||strings.Contains(t," benefit "){return "Ask who benefits from the version of events being circulated. Then verify it, rather than taking my word for it."}
  return "I can discuss the records assigned to you. Anything more requires a proper arrangement, not a promise in a message."
 };return ""
}
func deliverContact(s *State,id,q,source string){
 c:=s.World.Contacts[id];c.Familiarity=clamp(c.Familiarity+1);t:=" "+strings.Join(words(q)," ")+" ";if strings.Contains(t," thank you "){c.Respect=clamp(c.Respect+1)};if strings.Contains(t," ignored your advice ")||strings.Contains(t," ignore your advice "){c.Tension=clamp(c.Tension+1)};s.World.Contacts[id]=c;appendContact(s,id,id,replyContact(*s,id,q),source)
}
func deliverWorld(s *State){
 w:=ensureWorld(s);sort.Slice(w.Events,func(i,j int)bool{if w.Events[i].Due==w.Events[j].Due{return w.Events[i].ID<w.Events[j].ID};return w.Events[i].Due<w.Events[j].Due})
 remaining:=[]WorldEvent{};for _,v:=range w.Events{if v.Due>s.TimeMS{remaining=append(remaining,v);continue};if w.Delivered[v.ID]{continue}
 switch v.Kind{
 case "reply","reaction":if sourceClosed(w.Contacts[v.Contact]){continue};if !contactAvailable(*s,v.Contact){if s.TimeMS<=math.MaxInt64-60000{v.Due=s.TimeMS+60000;remaining=append(remaining,v);continue}};if v.Kind=="reaction"{appendContact(s,v.Contact,v.Contact,v.Text,"");notice(s,"Secure Messenger: contact update")}else{deliverContact(s,v.Contact,v.Text,"")}
 case "mail":
  if s.Apps!=nil&&len(s.Apps.Mail)<64-missionMailReserve(*s){exists:=false;for _,m:=range s.Apps.Mail{if m.ID=="g05-reference"{exists=true}};if !exists{body:="Attached: reference guide to independent records and confidence. This is training material, not an operational assignment.";s.Apps.Mail=append(s.Apps.Mail,LocalMail{ID:"g05-reference",From:"bureau@bureau.example",To:"operative@bureau.example",Subject:"Source provenance reference",Body:body,Folder:"Inbox"});text:="BUREAU REFERENCE / SOURCE PROVENANCE\nDistinguish observations, inferred claims and independently corroborated evidence. Hashes establish byte integrity, not authorship or truth.\n";w.Attachments["g05-reference"]=[]MailAttachment{{"provenance","provenance-guide.txt",text,caseDigest([]byte(text))}};notice(s,"Secure Mail: new formal reference")}}
 case "news":if len(w.News)<32{w.News=append(w.News,Bulletin{v.ID,"Training library updated",v.Text,s.TimeMS});notice(s,"Fictional bulletin updated")}
 }
 // Only fixed authored event IDs need durable delivered markers; dynamic replies are
 // removed atomically with delivery, so their unbounded IDs need not be retained.
 if v.Kind!="reply"&&v.Kind!="reaction"{w.Delivered[v.ID]=true}
 };w.Events=remaining
 for i,f:=range w.Favors{if f.Status=="offered"&&s.TimeMS>=f.Expires{f.Status="expired";w.Favors[i]=f}}
}
func ledger(s *State,id,reason string,amount int)error{
 w:=ensureWorld(s);if amount==0||amount>10000||amount< -10000||len(w.Ledger)>=128||w.Balance+amount<0||w.Balance+amount>100000{return fmt.Errorf("transaction unavailable")}
 for _,e:=range w.Ledger{if e.ID==id{return fmt.Errorf("transaction already recorded")}};w.Balance+=amount;w.Ledger=append(w.Ledger,LedgerEntry{id,reason,s.TimeMS,amount});return nil
}
func worldAction(s *State,a Action)(string,error){
 w:=ensureWorld(s)
 switch a.Kind{
 case "world.contacts":return caseJSON(publicContacts(*s)),nil
 case "world.calendar":return caseJSON(w.Events),nil
 case "world.news":return caseJSON(w.News),nil
 case "world.ledger":return caseJSON(struct{Balance int;Entries []LedgerEntry}{w.Balance,w.Ledger}),nil
 case "world.favors":return caseJSON(w.Favors),nil
 case "contact.renounce":if !a.Enabled||s.Investigation==nil||s.Investigation.Submitted!=""||w.Contacts[a.Target].ConsultedAttempt!=s.Investigation.Attempt{return "",fmt.Errorf("active consultation and explicit confirmation required")};if e:=closeSource(s,a.Target,"withdrawn","training-renunciation");e!=nil{return "",e};return "Cooperation permanently ended in this profile. Existing evidence and alternate records remain available.",nil
 case "contact.chat","contact.interview":
  contact,known:=contactDef(a.Target);if !known{return "",fmt.Errorf("unknown independent contact")};if sourceClosed(w.Contacts[a.Target]){return "",fmt.Errorf("source has permanently ended cooperation; use independent authorized records")};q:=strings.TrimSpace(a.Text);if q==""||len(q)>1024||!utf8.ValidString(q){return "",fmt.Errorf("enter a message of 1–1024 bytes")}
  if a.Kind=="contact.interview"{
   c:=s.Investigation;if c==nil||!a.Enabled{return "",fmt.Errorf("select evidence and confirm sharing with fictional contact")};d,ok:=caseSource(c,a.Path,false);if !ok||!c.Reads[d.ID]||!checkArtifact(*s,d){return "",fmt.Errorf("only observed authorized case sources may be shared")}
   if !contactAvailable(*s,a.Target){return "",fmt.Errorf("contact temporarily unavailable; no artifact shared")}
   relationship:=w.Contacts[a.Target];if relationship.ConsultedAttempt!=c.Attempt{relationship.ConsultedAttempt=c.Attempt;relationship.ReactionMask=0;relationship.Respect=clamp(relationship.Respect+2);relationship.Trust=clamp(relationship.Trust+1)};w.Contacts[a.Target]=relationship;appendContact(s,a.Target,"operative",q,d.ID);appendContact(s,a.Target,a.Target,"Regarding the shared record: "+interpretObservedSource(contact.ID,d,q),d.ID);return "Fictional source consultation recorded.",nil
  }
  if !contactAvailable(*s,a.Target){if len(w.Events)>=64||s.TimeMS>math.MaxInt64-60000{return "",fmt.Errorf("contact queue unavailable")};for _,e:=range w.Events{if e.ID==a.ID{return "",fmt.Errorf("message already queued")}};appendContact(s,a.Target,"operative",q,"");w.Events=append(w.Events,WorldEvent{a.ID,"reply",a.Target,q,s.TimeMS+60000});return "Message queued for the next virtual availability window.",nil}
  appendContact(s,a.Target,"operative",q,"");deliverContact(s,a.Target,q,"");return "Reply received.",nil
 case "contact.clear":
  c,ok:=w.Contacts[a.Target];if !ok||!a.Enabled{return "",fmt.Errorf("confirm contact transcript reset")};c.Messages=nil;c.ConsultedAttempt="";c.ReactionMask=0;w.Contacts[a.Target]=c;events:=[]WorldEvent{};for _,e:=range w.Events{if (e.Kind!="reply"&&e.Kind!="reaction")||e.Contact!=a.Target{events=append(events,e)}};w.Events=events;redactVolumeReceipts(s);return "",nil
 case "favor.offer":
  if a.Target!="ruiz"||!contactAvailable(*s,"ruiz")||len(w.Favors)>=16||s.TimeMS>math.MaxInt64-300000{return "",fmt.Errorf("offer unavailable")}
  for _,f:=range w.Favors{if f.Status=="offered"||f.Status=="accepted"{return "",fmt.Errorf("resolve existing offer first")}}
  w.Favors=append(w.Favors,Favor{a.ID,"ruiz","Optional fictional administrative archive consultation. Costs 50 credits; no access expansion.", "offered",50,s.TimeMS+300000});return "Offer available; accept or decline explicitly.",nil
 case "favor.accept","favor.decline","favor.settle":
  if !a.Enabled{return "",fmt.Errorf("confirmation required")}
  for i,f:=range w.Favors{if f.ID!=a.Target{continue};c:=w.Contacts[f.Contact]
   switch a.Kind{
   case "favor.accept":if sourceClosed(c){return "",fmt.Errorf("source cooperation ended")};if f.Status!="offered"||s.TimeMS>=f.Expires{return "",fmt.Errorf("offer expired or resolved")};if e:=ledger(s,a.ID,"Optional archive consultation",-f.Cost);e!=nil{return "",e};f.Status="accepted";c.Debt++;c.Trust=clamp(c.Trust+2)
   case "favor.decline":if f.Status!="offered"{return "",fmt.Errorf("offer not open")};f.Status="declined"
   case "favor.settle":if f.Status!="accepted"||c.Debt<1{return "",fmt.Errorf("no outstanding favor")};f.Status="settled";c.Debt--;c.Respect=clamp(c.Respect+3)
   };w.Contacts[f.Contact]=c;w.Favors[i]=f;return "Fictional favor updated. Authorization unchanged.",nil
  };return "",fmt.Errorf("unknown offer")
 case "mail.attachment.list":return caseJSON(attachmentMetadata(w.Attachments[a.Target])),nil
 case "mail.attachment.read","mail.attachment.save":
  for _,v:=range w.Attachments[a.Target]{if v.ID!=a.Path{continue};if a.Kind=="mail.attachment.read"{return v.Text,nil};if !a.Enabled{return "",fmt.Errorf("confirm virtual attachment save")};p:=Home+"/Downloads/"+v.Name;return apply(s,Action{ID:a.ID,Kind:"file.create",Path:p,Text:v.Text})};return "",fmt.Errorf("unknown attachment")
 }
 return "",fmt.Errorf("unknown world action")
}
type AttachmentInfo struct{ ID,Name,Digest string; Bytes int }
func attachmentMetadata(v []MailAttachment)[]AttachmentInfo{out:=[]AttachmentInfo{};for _,a:=range v{out=append(out,AttachmentInfo{a.ID,a.Name,a.Digest,len(a.Text)})};return out}
func validateWorld(s State)error{
 w:=s.World;if w==nil{return nil}
 if w.Version!=1||len(w.Contacts)!=len(contacts)||w.Delivered==nil||len(w.Delivered)>2||len(w.Events)>64||len(w.Ledger)<1||len(w.Ledger)>128||len(w.Favors)>16||len(w.News)>32||w.Attachments==nil||len(w.Attachments)>1{return fmt.Errorf("invalid world limits")}
 for id,c:=range w.Contacts{if e:=validateSourceStatus(c,s.TimeMS);e!=nil{return e};if _,ok:=contactDef(id);!ok||len(c.Messages)>80||c.ReactionMask>7||c.ConsultedAttempt==""&&c.ReactionMask!=0||c.ConsultedAttempt!=""&&!validID(c.ConsultedAttempt)||c.Debt<0||c.Debt>16{return fmt.Errorf("invalid contact")};for _,n:=range []int{c.Respect,c.Trust,c.Familiarity,c.Tension}{if n<0||n>100{return fmt.Errorf("invalid contact relationship")}};var prev uint64;for _,m:=range c.Messages{if m.Sequence<=prev||m.Sequence>c.NextSequence||m.TimeMS<0||m.TimeMS>s.TimeMS||m.Sender!="operative"&&m.Sender!=id||m.Text==""||len(m.Text)>2048||len(m.Source)>128{return fmt.Errorf("invalid message")};prev=m.Sequence}}
 seen:=map[string]bool{};for _,v:=range w.Events{if !validID(v.ID)||seen[v.ID]||v.Due<s.TimeMS||len(v.Text)>1024||w.Delivered[v.ID]{return fmt.Errorf("invalid world event")};seen[v.ID]=true;switch v.Kind{case "reply":if _,ok:=contactDef(v.Contact);!ok{return fmt.Errorf("invalid reply contact")};case "reaction":if _,ok:=contactDef(v.Contact);!ok||!validReaction(v.Contact,v.Text){return fmt.Errorf("invalid contact reaction")};case "mail":if v.ID!="intro-mail"||v.Contact!=""{return fmt.Errorf("invalid mail event")};case "news":if v.ID!="intro-news"||v.Contact!=""{return fmt.Errorf("invalid news event")};default:return fmt.Errorf("invalid world event kind")}}
 for id,v:=range w.Delivered{if !v||id!="intro-mail"&&id!="intro-news"{return fmt.Errorf("invalid delivery marker")}}
 balance:=0;seen=map[string]bool{};for i,v:=range w.Ledger{if !validID(v.ID)||seen[v.ID]||v.TimeMS<0||v.TimeMS>s.TimeMS||len(v.Reason)>128||v.Amount==0||v.Amount>10000||v.Amount< -10000||i==0&&(v.ID!="opening"||v.Amount!=1000){return fmt.Errorf("invalid ledger")};seen[v.ID]=true;balance+=v.Amount;if balance<0||balance>100000{return fmt.Errorf("invalid balance")}};if balance!=w.Balance{return fmt.Errorf("ledger imbalance")}
 debt:=0;seen=map[string]bool{};for _,v:=range w.Favors{if !validID(v.ID)||seen[v.ID]||v.Contact!="ruiz"||v.Cost!=50||v.Expires<0||len(v.Description)>512{return fmt.Errorf("invalid favor")};seen[v.ID]=true;switch v.Status{case "offered":if v.Expires<=s.TimeMS{return fmt.Errorf("expired offer")};case "accepted":debt++;case "declined","expired","settled":default:return fmt.Errorf("invalid favor status")}};if debt!=w.Contacts["ruiz"].Debt{return fmt.Errorf("favor debt mismatch")}
 for _,v:=range w.News{if !validID(v.ID)||len(v.Title)>128||len(v.Body)>1024||v.TimeMS<0||v.TimeMS>s.TimeMS{return fmt.Errorf("invalid bulletin")}}
 for id,items:=range w.Attachments{if id!="g05-reference"||len(items)!=1||s.Apps==nil{return fmt.Errorf("invalid attachments")};found:=false;for _,m:=range s.Apps.Mail{if m.ID==id{found=true}};if !found{return fmt.Errorf("attachment without mail")};for _,v:=range items{if v.ID!="provenance"||v.Name!="provenance-guide.txt"||len(v.Text)>8192||v.Digest!=caseDigest([]byte(v.Text)){return fmt.Errorf("invalid attachment")}}}
 return nil
}
func worldSite(s State,address string)(Site,bool){
 v,ok:=siteByAddress(address);if !ok{return v,false};if address=="bulletin.example"&&s.World!=nil{var b strings.Builder;for _,n:=range s.World.News{fmt.Fprintf(&b,"%s — %d virtual seconds\n%s\n\n",n.Title,n.TimeMS/1000,n.Body)};v.Body=b.String()};return v,true
}
func worldProgress(s *State,kind string){
 m:=ensureMarlowe(s);contactProgress(s,kind)
 switch kind{
 case "contradiction":marloweEvent(s,"contradiction",[]string{"A contradiction is a useful result. Do not repair it by inventing an explanation.","That changes what can be asserted, not what we wish were true."},false)
 case "seal":m.Respect=clamp(m.Respect+2);marloweEvent(s,"discovery",[]string{"Good. A seal preserves the record. It doesn't make every claim in it true.","That's a properly preserved piece of evidence. A promising development."},false)
 case "submit":m.Respect=clamp(m.Respect+4);m.Trust=clamp(m.Trust+2);marloweEvent(s,"completion",[]string{"Well done. A defensible report, and the equipment is still intact.","A considered report. That's rather more valuable than a dramatic conclusion."},false)
 }
}

var contactReactions=map[string]map[string]string{
 "vance":{"seal":"You have preserved a record. Be careful not to mistake its integrity for certainty about a person.","contradiction":"A contradiction matters. Compare the pattern before drawing conclusions about motive.","submit":"You did good work. Keep the limits of the assessment in view."},
 "shaw":{"seal":"Good. Keep the original and the account separate. They are not always telling the same story.","contradiction":"Well, that's interesting. Check what the original record actually says.","submit":"Not bad, desk jockey. A conclusion you can defend is worth having."},
 "ruiz":{"seal":"A preserved record is more useful than a persuasive rumor. Keep your obligations clear.","contradiction":"Ask who benefits from the conflicting accounts. Don't assume the answer.","submit":"You're becoming useful. Keep the records and your promises straight."},
}
func validReaction(id,text string)bool{for _,v:=range contactReactions[id]{if text==v{return true}};return false}
func contactProgress(s *State,kind string){
 if s.Investigation==nil{return};w:=ensureWorld(s);attempt:=s.Investigation.Attempt
 var bit uint8;switch kind{case "seal":bit=1;case "contradiction":bit=2;case "submit":bit=4;default:return}
 for _,d:=range contacts{
  c:=w.Contacts[d.ID];if sourceClosed(c)||c.ConsultedAttempt!=attempt||c.ReactionMask&bit!=0{continue}
  text:=contactReactions[d.ID][kind]
  if contactAvailable(*s,d.ID){appendContact(s,d.ID,d.ID,text,"");notice(s,"Secure Messenger: contact update")}else{
   if len(w.Events)>=64||s.TimeMS>math.MaxInt64-60000{continue}
   id:="reaction-"+caseDigest([]byte(attempt+"/"+d.ID+"/"+kind))[:32]
   w.Events=append(w.Events,WorldEvent{id,"reaction",d.ID,text,s.TimeMS+60000})
  }
  c=w.Contacts[d.ID];c.ReactionMask|=bit;c.Respect=clamp(c.Respect+1);if kind=="submit"{c.Trust=clamp(c.Trust+1)};w.Contacts[d.ID]=c
 }
}
