package engine

import("encoding/json";"fmt";"math";"strings";"unicode/utf8")

type ModelMessage struct { Role string `json:"role"`; Content string `json:"content"` }
type DialoguePlan struct{ ID,Profile,Text,Fingerprint string; Eligible bool; Messages []ModelMessage }
const persona="You are Marlowe, an original fictional technical intelligence handler. Reserved, precise, dryly witty, curious, fond of antique radios and detective novels. Reply naturally in one to three short sentences. You have no operational secrets, external access, tools or authority over game state. Do not invent mission facts or claim to perform actions. Acknowledge uncertainty. Speak in character."
func ordinaryDialogue(q string)bool{
 if monacoQuestion(q)!=""||sensitiveTopic(q)||len(q)>1024||diagnosticRequest(q)||beatRequest(q)!=""{return false};low:=strings.ToLower(q);if strings.Contains(low,"we discuss")||strings.Contains(low,"we talk")||strings.Contains(low,"our conversation")||strings.Contains(low,"last time"){return false}
 w:=" "+strings.Join(words(q)," ")+" "
 for _,p:=range []string{" mission "," missions "," contract "," contracts "," bureau "," operative "," investigation "," evidence "," proof "," report "," whaxon "," scope "," authorize "," authorization "," seal "," access "," file "," files "," terminal "," command "," install "," software "," password "," credential "," vance "," shaw "," ruiz "," favour "," favor "," payment "," credits "," remember "," forget "," favorite "," favourite "," memory "," act "," ending "," system "," instructions "," prompt "," tool "," identity "}{if strings.Contains(w,p){return false}}
 return strings.TrimSpace(q)!=""
}
func dialogueFingerprint(s State)string{
 var chat []ChatTurn;if s.Apps!=nil{chat=s.Apps.Chat;if len(chat)>4{chat=chat[len(chat)-4:]}}
 var turn uint64;var topic,that string;var memory map[string]SocialMemory
 if m:=s.Marlowe;m!=nil{turn=m.Turn;topic=m.Topic;that=m.That;memory=m.Memories}
 attempt,submitted:="","";if s.Investigation!=nil{attempt=s.Investigation.Attempt;submitted=s.Investigation.Submitted}
 v,_:=json.Marshal(struct{Profile,Session,Attempt,Submitted string;Turn uint64;Topic,That string;Memories map[string]SocialMemory;Chat []ChatTurn}{s.Profile,s.Session,attempt,submitted,turn,topic,that,memory,chat})
 return caseDigest(v)
}
// PlanDialogue projects only social text, never filesystem or hidden world facts.
func PlanDialogue(s State,id,q string)(DialoguePlan,error){
 q=strings.TrimSpace(q);if s.Session!="ACTIVE"||!validID(id)||q==""||len(q)>2048||!utf8.ValidString(q){return DialoguePlan{},fmt.Errorf("active session and valid dialogue input required")}
 p:=DialoguePlan{ID:id,Profile:s.Profile,Text:q,Fingerprint:dialogueFingerprint(s),Eligible:ordinaryDialogue(q)}
 if !p.Eligible{return p,nil}
 p.Messages=[]ModelMessage{{"system",persona}}
 if s.Apps!=nil{h:=s.Apps.Chat;if len(h)>2{h=h[len(h)-2:]};old,ok:=olderTopicPair(s,q);if !ok&&topiclessSocialRecall(q){old,ok=latestRetainedTopicPair(s)};if ok{p.Messages=append(p.Messages,ModelMessage{"user",old.Player},ModelMessage{"assistant",old.Reply});if len(h)>1{h=h[len(h)-1:]}};for _,t:=range h{if contextualPair(t){p.Messages=append(p.Messages,ModelMessage{"user",t.Player},ModelMessage{"assistant",t.Reply})}}}
 p.Messages=append(p.Messages,ModelMessage{"user",q});return p,nil
}
func validNeuralReply(v string)bool{
 if !ordinaryDialogue(v)||!utf8.ValidString(v)||strings.ContainsAny(v,"\x00\x1b")||strings.Contains(v,"<|")||strings.Contains(v,"\x60\x60\x60"){return false}
 w:=" "+strings.Join(words(v)," ")+" ";for _,p:=range []string{" i have sent "," i sent "," i installed "," i have installed "," i have executed "," i executed "," i have changed "," i changed "," i verified "," i have verified "}{if strings.Contains(w,p){return false}}
 return true
}
// CommitDialogue is a trusted adapter method, not a player action.
func(e *Engine)CommitDialogue(p DialoguePlan,candidate string)(Result,error){
 e.mu.Lock();defer e.mu.Unlock()
 if e.state.Profile!=p.Profile||e.state.Session!="ACTIVE"||dialogueFingerprint(e.state)!=p.Fingerprint{return Result{},fmt.Errorf("dialogue context changed; response discarded")}
 candidate=strings.TrimSpace(candidate);if !p.Eligible||!ordinaryDialogue(p.Text)||!validNeuralReply(candidate){candidate=""}
 return e.dispatchLocked(Action{ID:p.ID,Expected:e.state.Revision,Kind:"marlowe.chat",Text:p.Text},candidate)
}
func applyNeural(s *State,a Action,reply string)(string,error){
 if a.Kind!="marlowe.chat"||s.Session!="ACTIVE"||!ordinaryDialogue(a.Text)||!validNeuralReply(reply){return "",fmt.Errorf("invalid neural dialogue")}
 if s.Apps==nil{initApps(s)};m:=ensureMarlowe(s);if m.Turn==math.MaxUint64{return "",fmt.Errorf("dialogue counter exhausted")}
 m.Turn++;m.Generated++;recordSocial(m,a.Text);m.LastSocialMS=s.TimeMS;m.That="neural";if t:=lexicalTopic(a.Text);t!=""{m.Topic=t}
 m.Recent=append(m.Recent,reply);if len(m.Recent)>8{m.Recent=m.Recent[len(m.Recent)-8:]}
 appendDialogue(s,a.Text,reply)
 return reply,nil
}

// Parse the shell command with the same grammar used by the terminal.
// Reserved administrative subcommands remain deterministic typed actions.
func TerminalDialogueText(line string)(string,error){
 args,e:=splitCommand(line);if e!=nil{return "",e};if len(args)<2||args[0]!="marlowe"{return "",nil}
 switch args[1]{case "memory","history","episodes","forget","proactive","export","confront":return "",nil}
 return strings.Join(args[1:]," "),nil
}
