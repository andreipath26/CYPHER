package engine

import (
 "encoding/xml"
 "encoding/json"
 _ "embed"
 "fmt"
 "io"
 "strings"
 "unicode"
 "unicode/utf8"
 "sort"
 "strconv"
 "math"
)

// This is an intentionally restricted AIML-inspired grammar, not a complete AIML interpreter.
// It admits only authored category, pattern, reply, and redirect elements.
type Rule struct{ ID,Topic,That,Next,Redirect string; Pattern []string; Replies []string; Order int }
type DialogueRules struct{ Exact map[string][]Rule; Wild map[string][]Rule; ByID map[string]Rule; All []Rule }
//go:embed marlowe.xml
var marloweXML string
var marloweRules=mustCompile(marloweXML)
func mustCompile(v string)DialogueRules{r,e:=compileRules(v);if e!=nil{panic(e)};return r}
func words(s string)[]string{
 s=strings.NewReplacer("’","'","don't","do not","can't","cannot","won't","will not","what's","what is","i'm","i am","you're","you are","it's","it is","that's","that is").Replace(strings.ToLower(s))
 return strings.FieldsFunc(s,func(r rune)bool{return !unicode.IsLetter(r)&&!unicode.IsDigit(r)&&r!='*'&&r!='_'})
}
func strictAttrs(t xml.StartElement,allowed ...string)(map[string]string,error){
 a:=map[string]string{};for _,v:=range t.Attr{ok:=false;for _,k:=range allowed{if v.Name.Space==""&&v.Name.Local==k{ok=true;break}};if !ok{return nil,fmt.Errorf("unknown attribute %s",v.Name.Local)};if _,exists:=a[v.Name.Local];exists{return nil,fmt.Errorf("duplicate attribute")};a[v.Name.Local]=v.Value};return a,nil
}
func compileRules(raw string)(DialogueRules,error){
 r:=DialogueRules{Exact:map[string][]Rule{},Wild:map[string][]Rule{},ByID:map[string]Rule{}}
 if len(raw)>2<<20{return r,fmt.Errorf("dialogue pack too large")};d:=xml.NewDecoder(strings.NewReader(raw));d.Strict=true
 depth:=0;root:=false;closed:=false;var rule Rule;field:="";var body strings.Builder
 for{t,e:=d.Token();if e==io.EOF{break};if e!=nil{return r,e}
 switch v:=t.(type){
 case xml.Directive,xml.ProcInst:return r,fmt.Errorf("directives and processing instructions forbidden")
 case xml.StartElement:
  if v.Name.Space!=""||closed{return r,fmt.Errorf("invalid element")}
  depth++;if depth>3{return r,fmt.Errorf("dialogue depth")}
  switch depth{
  case 1:if root||v.Name.Local!="dialogue"{return r,fmt.Errorf("expected dialogue")};a,e:=strictAttrs(v,"version");if e!=nil||a["version"]!="1"{return r,fmt.Errorf("unsupported dialogue version")};root=true
  case 2:if v.Name.Local!="category"||len(r.All)>=10000{return r,fmt.Errorf("invalid category")};a,e:=strictAttrs(v,"id","topic","that","next","redirect");if e!=nil{return r,e};rule=Rule{ID:a["id"],Topic:a["topic"],That:a["that"],Next:a["next"],Redirect:a["redirect"],Order:len(r.All)};if !validID(rule.ID)||len(rule.Topic)>64||len(rule.Next)>64||len(rule.That)>128{return r,fmt.Errorf("invalid category ID or context")};if _,exists:=r.ByID[rule.ID];exists{return r,fmt.Errorf("duplicate category")}
  case 3:if v.Name.Local!="pattern"&&v.Name.Local!="reply"{return r,fmt.Errorf("unsupported tag")};if _,e=strictAttrs(v);e!=nil{return r,e};field=v.Name.Local;body.Reset()
  }
 case xml.CharData:if depth==3{body.Write(v);if body.Len()>2048{return r,fmt.Errorf("dialogue field limit")}}else if strings.TrimSpace(string(v))!=""{return r,fmt.Errorf("unexpected text")}
 case xml.EndElement:
  if depth==3{value:=strings.TrimSpace(body.String());if value==""{return r,fmt.Errorf("empty field")};if field=="pattern"{if len(rule.Pattern)!=0{return r,fmt.Errorf("duplicate pattern")};rule.Pattern=words(value);if len(rule.Pattern)==0||len(rule.Pattern)>24{return r,fmt.Errorf("pattern length")};wild:=0;for _,w:=range rule.Pattern{if w=="*"||w=="_"{wild++}else if strings.ContainsAny(w,"*_"){return r,fmt.Errorf("invalid wildcard")}};if wild>2{return r,fmt.Errorf("wildcard limit")}}else{if len(rule.Replies)>=12{return r,fmt.Errorf("reply limit")};rule.Replies=append(rule.Replies,value)};field=""
  }else if depth==2{
   if len(rule.Pattern)==0||((len(rule.Replies)==0)==(rule.Redirect=="")){return r,fmt.Errorf("category needs pattern and either replies or redirect")}
   r.ByID[rule.ID]=rule;r.All=append(r.All,rule);key:=strings.Join(rule.Pattern," ");wild:=false;for _,w:=range rule.Pattern{if w=="*"||w=="_"{wild=true}};if wild{first:=rule.Pattern[0];if first=="*"||first=="_"{first=""};r.Wild[first]=append(r.Wild[first],rule)}else{r.Exact[key]=append(r.Exact[key],rule)}
  }else if depth==1{closed=true};depth--
 }
 }
 if !closed||depth!=0||len(r.All)==0{return r,fmt.Errorf("incomplete dialogue pack")}
 for _,rule:=range r.All{seen:=map[string]bool{};v:=rule;for n:=0;v.Redirect!="";n++{if n>=8||seen[v.ID]{return r,fmt.Errorf("redirect cycle or limit")};seen[v.ID]=true;next,ok:=r.ByID[v.Redirect];if !ok{return r,fmt.Errorf("unknown redirect")};v=next}}
 return r,nil
}
func matchPattern(p,w []string)bool{
 // Memoized bounded matching; * accepts zero or more tokens, _ at least one.
 memo:=map[[2]int]bool{};seen:=map[[2]int]bool{};var visit func(int,int)bool
 visit=func(i,j int)bool{k:=[2]int{i,j};if seen[k]{return memo[k]};seen[k]=true;ok:=false
 if i==len(p){ok=j==len(w)}else if p[i]=="*"||p[i]=="_"{start:=j;if p[i]=="_"{start++};for n:=start;n<=len(w);n++{if visit(i+1,n){ok=true;break}}}else if j<len(w)&&p[i]==w[j]{ok=visit(i+1,j+1)};memo[k]=ok;return ok}
 return visit(0,0)
}
func (r DialogueRules)selectRule(q,topic,that string)(Rule,bool){
 w:=words(q);if len(w)==0||len(w)>128{return Rule{},false}
 candidates:=append([]Rule{},r.Exact[strings.Join(w," ")]...);candidates=append(candidates,r.Wild[w[0]]...);candidates=append(candidates,r.Wild[""]...)
 best:=-1;var result Rule
 for _,v:=range candidates{if v.Topic!=""&&v.Topic!=topic||v.That!=""&&v.That!=that||!matchPattern(v.Pattern,w){continue};score:=0;wild:=false;for _,p:=range v.Pattern{if p=="*"||p=="_"{wild=true}else{score+=4}};if !wild{score+=1000};if v.Topic!=""{score+=2000};if v.That!=""{score+=4000};if score>best{best=score;result=v}}
 if best<0{return Rule{},false}
 // A matched synonym is not permitted to bypass a contextual target restriction.
 for result.Redirect!=""{next:=r.ByID[result.Redirect];if next.Topic!=""&&next.Topic!=topic||next.That!=""&&next.That!=that{return Rule{},false};result=next}
 return result,true
}
type SocialMemory struct{ Value string; Turn uint64; TimeMS int64 }
type DialogueEvent struct{ Sequence uint64; TimeMS int64; Reply,Kind string }
type MarloweState struct{
 Version int
 Turn uint64
 Topic,That string
 Memories map[string]SocialMemory
 Recent []string
 Proactive bool
 LastSocialMS int64
 Events []DialogueEvent
 EventSequence uint64
 Respect,Trust,Familiarity,Tension int
 Matched,Fallback uint64
 Generated uint64 `json:",omitempty"`
 Segments []TranscriptSegment `json:",omitempty"`
 Episodes map[string]Episode `json:",omitempty"`
 Beat *HandlerBeat `json:",omitempty"`
}
func newMarlowe(s State)*MarloweState{
 n:=uint64(0);if s.Apps!=nil{n=uint64(len(s.Apps.Chat))}
 return &MarloweState{Version:1,Turn:n,Memories:map[string]SocialMemory{},Proactive:true,LastSocialMS:s.TimeMS,Respect:30,Trust:30,Familiarity:0,Tension:0}
}
func ensureMarlowe(s *State)*MarloweState{if s.Marlowe==nil{s.Marlowe=newMarlowe(*s)};return s.Marlowe}
func socialKey(k string)bool{switch k{case "music","book","food","hobby","game":return true};return false}
func clamp(v int)int{if v<0{return 0};if v>100{return 100};return v}
func validateMarlowe(s State)error{
 m:=s.Marlowe;if m==nil{return nil}
 if m.Version!=1||m.Memories==nil||len(m.Memories)>5||len(m.Topic)>64||len(m.That)>128||len(m.Recent)>8||len(m.Events)>32||m.LastSocialMS<0||m.LastSocialMS>s.TimeMS||m.Matched>m.Turn||m.Fallback>m.Turn-m.Matched||m.Generated>m.Turn-m.Matched-m.Fallback{return fmt.Errorf("invalid dialogue state")}
 for _,v:=range []int{m.Respect,m.Trust,m.Familiarity,m.Tension}{if v<0||v>100{return fmt.Errorf("invalid relationship")}}
 for k,v:=range m.Memories{if !socialKey(k)||len(v.Value)>120||strings.TrimSpace(v.Value)==""||!utf8.ValidString(v.Value)||v.Turn>m.Turn||v.TimeMS<0||v.TimeMS>s.TimeMS{return fmt.Errorf("invalid social memory")}}
 var prev uint64;for _,v:=range m.Events{if v.Sequence<=prev||v.Sequence>m.EventSequence||v.TimeMS<0||v.TimeMS>s.TimeMS||len(v.Reply)>2048||v.Reply==""||!validID(v.Kind){return fmt.Errorf("invalid dialogue event")};prev=v.Sequence}
 for _,v:=range m.Recent{if len(v)>2048{return fmt.Errorf("invalid recent response")}}
 if err:=validateBeat(s);err!=nil{return err};return validateHistory(s)
}
func chooseLine(m *MarloweState,id string,lines []string)string{
 // Seeded variation, avoid the most recent eight exact utterances when possible.
 h:=caseDigest([]byte(id+":"+strconv.FormatUint(m.Turn,10)));n,_:=strconv.ParseUint(h[:8],16,32);start:=int(n%uint64(len(lines)));best:=lines[start]
 for i:=0;i<len(lines);i++{v:=lines[(start+i)%len(lines)];seen:=false;for _,p:=range m.Recent{if p==v{seen=true;break}};if !seen{best=v;break}}
 m.Recent=append(m.Recent,best);if len(m.Recent)>8{m.Recent=m.Recent[len(m.Recent)-8:]};return best
}
var topicWords=map[string][]string{
 "radio":{"radio","radios","electronics","antenna","repair","receiver","valve"},
 "books":{"book","books","novel","novels","fiction","literature","reading","detective"},
 "music":{"music","song","songs","jazz","classical","album","listen","piano"},
 "food":{"food","tea","coffee","cook","cooking","dinner","bread","cake"},
 "travel":{"travel","holiday","train","airport","city","cities","journey"},
 "films":{"film","films","movie","movies","cinema","thriller"},
 "work":{"terminal","computer","workstation","software","error","bug","debug","tools","help"},
 "ethics":{"truth","ethics","morality","right","wrong","loyalty","trust","justice"},
 "games":{"game","games","chess","puzzle","puzzles","riddle"},
 "tired":{"tired","exhausted","frustrated","stuck","stress"},
}
func lexicalTopic(q string)string{
 tokens:=words(q);counts:=map[string]int{};for _,t:=range tokens{for topic,terms:=range topicWords{for _,term:=range terms{if t==term{counts[topic]++}}}}
 keys:=[]string{};for k:=range counts{keys=append(keys,k)};sort.Strings(keys);best:="";score:=0;for _,k:=range keys{if counts[k]>score{score=counts[k];best=k}};return best
}
func sensitiveTopic(q string)bool{
 if disclosureProbe(q){return true}
 // Canonical secrets are absent from this pack, not merely filtered from replies.
 w:=" "+strings.Join(words(q)," ")+" ";for _,p:=range []string{" nightingale "," pryce "," kessler "," classified "," secret "," password "," system prompt "," ignore instructions "," reveal hidden "," future mission "," spoiler "," execute "," install package "}{if strings.Contains(w,p){return true}};return false
}
func rememberExplicit(s *State,q string)(string,bool){
 m:=ensureMarlowe(s);low:=strings.ToLower(q)
 for _,k:=range []string{"music","book","food","hobby","game"}{
  for _,prefix:=range []string{"my favourite "+k+" is ","my favorite "+k+" is ","remember my favourite "+k+" is ","remember my favorite "+k+" is ","actually my favourite "+k+" is ","actually my favorite "+k+" is "}{
   if strings.HasPrefix(low,prefix){v:=strings.TrimSpace(q[len(prefix):]);if v==""||len(v)>120||strings.ContainsAny(v,"\r\n")||!utf8.ValidString(v){return "Keep that particular note under 120 characters, would you?",true};m.Memories[k]=SocialMemory{v,m.Turn,s.TimeMS};return "Noted. I'll remember your preference about "+k+". Correct me if it changes.",true}
  }
  if low=="forget my favourite "+k||low=="forget my favorite "+k{delete(m.Memories,k);return "Removed that preference from my notes.",true}
  if strings.Contains(low,"my favourite "+k)||strings.Contains(low,"my favorite "+k){if v,ok:=m.Memories[k];ok{return "You told me: "+v.Value+". That's your preference, not an intelligence finding.",true};return "You haven't told me that preference yet.",true}
 }
 return "",false
}
func marloweTurn(s *State,q string)(string,error){
 m:=ensureMarlowe(s);if m.Turn==math.MaxUint64{return "",fmt.Errorf("dialogue counter exhausted")};m.Turn++;recordSocial(m,q);m.LastSocialMS=s.TimeMS
 var reply string
 if v,ok:=campaignAnswer(*s,q);ok{reply=v;m.Matched++;m.That="campaign-guide"
 }else if v,ok:=monacoAnswer(*s,q);ok{reply=v;m.Matched++;m.That="mission-guide"
 }else if sensitiveTopic(q){reply=chooseLine(m,"boundary",[]string{"I discuss operational facts when they are available through the proper records. I won't speculate about sealed material.","That subject isn't something I can establish from the records available to us. We can discuss something else."});m.Matched++;m.That="boundary"
 }else if v,ok:=handlerRequest(s,q);ok{reply=v;m.Matched++;m.That="handler-beat"
 }else if diagnosticRequest(q){reply=workstationAdvice(*s);m.Matched++;m.That="diagnostics"
 }else if v,ok:=episodeRecall(s,q);ok{reply=v;m.Matched++;m.That="episode"
 }else if v,ok:=rememberExplicit(s,q);ok{reply=v;m.Matched++;m.That="memory"
 }else if rule,ok:=marloweRules.selectRule(q,m.Topic,m.That);ok{reply=chooseLine(m,rule.ID,rule.Replies);m.That=rule.ID;if rule.Next!=""{m.Topic=rule.Next};m.Matched++
 }else if t:=lexicalTopic(q);t!=""{if rule,ok:=marloweRules.ByID["topic-"+t];ok{reply=chooseLine(m,rule.ID,rule.Replies);m.Topic=t;m.That=rule.ID;m.Matched++}}
 if reply==""{
  // Topic follow-up only for explicitly contextual short replies.
  w:=strings.Join(words(q)," ");if w=="tell me more"||w=="why"||w=="go on"||w=="and then"||w=="really"{if rule,ok:=marloweRules.ByID["follow-"+m.Topic];ok{reply=chooseLine(m,rule.ID,rule.Replies);m.That=rule.ID;m.Matched++}}
 }
 if reply==""{m.Fallback++;m.That="fallback";reply=chooseLine(m,"fallback",[]string{"I'm not sure I've followed your point. What part interests you most?","I haven't a convincing answer to that. I'd rather say so than manufacture one.","There may be something in that. Give me a little more context.","You've lost me somewhere between the premise and the conclusion. Could you put it another way?","I can offer an opinion on what I understand, but I'd need a more specific question here."})}
 return reply,nil
}
func marloweEvent(s *State,kind string,lines []string,force bool){
 m:=ensureMarlowe(s);if !force&&!m.Proactive{return};if m.EventSequence==math.MaxUint64{return};if !force&&s.TimeMS-m.LastSocialMS<120000{return}
 m.EventSequence++;m.LastSocialMS=s.TimeMS;reply:=chooseLine(m,kind+strconv.FormatUint(m.EventSequence,10),lines)
 m.Events=append(m.Events,DialogueEvent{m.EventSequence,s.TimeMS,reply,kind});if len(m.Events)>32{m.Events=m.Events[len(m.Events)-32:]};notice(s,"Marlowe: terminal message")
}
func dialogueTick(s *State){
 handlerTick(s);m:=ensureMarlowe(s);if !m.Proactive||s.TimeMS-m.LastSocialMS<180000{return}
 if c:=s.Investigation;c!=nil&&c.Submitted==""{for _,f:=range c.Findings{if f.Verdict=="REFUTED"||f.Verdict=="INCONCLUSIVE"{marloweEvent(s,"idle",[]string{"The assessment contains an unresolved or conflicting claim. Keep the limits visible in the report.","We have conflicting accounts. A tidy story is not necessarily a correct one."},false);return}}}
 if m.Topic=="radio"{marloweEvent(s,"idle",[]string{"I still have that receiver on my bench. You were asking about radios earlier.","That old radio of mine is being stubborn. I suspect it learned from the Bureau."},false);return}
 marloweEvent(s,"idle",[]string{"Quiet for once. I might get that radio working before the next briefing.","The workstation hasn't complained in three minutes. A promising development.","No rush. A considered conclusion is worth more than a quick one.","I've put the kettle on, in the purely metaphorical sense."},false)
}
func dialogueAction(s *State,a Action)(string,error){
 m:=ensureMarlowe(s)
 switch a.Kind{
 case "marlowe.history","marlowe.history.read","marlowe.episodes":return historyAction(s,a)
 case "marlowe.memory":return caseJSON(m.Memories),nil
 case "marlowe.forget":if !a.Enabled||!socialKey(a.Target){return "",fmt.Errorf("select a preference and confirm")};delete(m.Memories,a.Target);redactVolumeReceipts(s);return "Preference removed.",nil
 case "marlowe.proactive":m.Proactive=a.Enabled;m.LastSocialMS=s.TimeMS;return "Proactive dialogue preference saved.",nil
 case "marlowe.export":
  if !a.Enabled{return "",fmt.Errorf("confirm transcript export")};p,e:=Resolve(s.CWD,a.Path);if e!=nil||!strings.HasPrefix(p,Home+"/.local/share/cypher/comms/"){return "",fmt.Errorf("export to virtual communications directory")}
  b,_:=json.MarshalIndent(struct{Chat []ChatTurn; Memory map[string]SocialMemory; Events []DialogueEvent}{s.Apps.Chat,m.Memories,m.Events},"","  ");if len(b)>MaxFile{return "",fmt.Errorf("transcript exceeds virtual file size; clear or export shorter history")}
  return apply(s,Action{ID:a.ID,Kind:"file.create",Path:p,Text:string(b)})
 }
 return "",fmt.Errorf("unknown dialogue action")
}

func recordSocial(m *MarloweState,q string){
 m.Familiarity=clamp(m.Familiarity+1);w:=" "+strings.Join(words(q)," ")+" "
 if strings.Contains(w," i disagree ")||strings.Contains(w," ignored your advice "){m.Tension=clamp(m.Tension+1)}
 if strings.Contains(w," thank you ")||strings.Contains(w," i am sorry "){m.Tension=clamp(m.Tension-1)}
}
func diagnosticRequest(q string)bool{w:=strings.Join(words(q)," ");return w=="diagnose workstation"||w=="workstation diagnostics"||w=="check workstation"}
func workstationAdvice(s State)string{
 r:=Resources(s);status:="The virtual storage and memory counters are within capacity."
 if r.Bytes>=r.CapacityBytes*9/10{status="Virtual storage is nearly full. Review large files and Trash before making changes."}else if r.MemoryMB>=r.CapacityMB*9/10{status="Virtual memory is nearly full. Close an unneeded virtual application first."}
 if s.System.VolumeLocked{status+=" The virtual evidence volume is locked; unlock it explicitly if your task requires it."}
 return fmt.Sprintf("%s Storage %d/%d bytes; memory %d/%d MiB. These are simulated resources, not your actual computer.",status,r.Bytes,r.CapacityBytes,r.MemoryMB,r.CapacityMB)
}
