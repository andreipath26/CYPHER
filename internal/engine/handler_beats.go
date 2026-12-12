package engine

import("fmt";"strings";"math")

// The handler clock is scoped to the current authored assessment, separate
// from the social dialogue clock. No generative text can trigger its events.
type HandlerBeat struct{
 Attempt string
 ProgressMS int64
 Tier int
 SilenceDue int64
 SilenceObserved bool
}
func handlerProgress(s *State){
 if s.Investigation==nil{return};m:=ensureMarlowe(s)
 if m.Beat==nil||m.Beat.Attempt!=s.Investigation.Attempt{m.Beat=&HandlerBeat{Attempt:s.Investigation.Attempt}}
 m.Beat.ProgressMS=s.TimeMS;m.Beat.Tier=0
 if s.Investigation.Submitted!=""{m.Beat.SilenceDue=0}
}
func validateBeat(s State)error{
 m:=s.Marlowe;if m==nil||m.Beat==nil{return nil};b:=m.Beat
 if s.Investigation==nil||b.Attempt!=s.Investigation.Attempt||b.ProgressMS<0||b.ProgressMS>s.TimeMS||b.Tier<0||b.Tier>4||b.SilenceDue<0||b.SilenceDue!=0&&(b.SilenceDue<=s.TimeMS||b.SilenceDue-s.TimeMS>3000||b.SilenceObserved||s.Investigation.Submitted!=""){return fmt.Errorf("invalid handler beat")}
 if b.SilenceObserved||b.SilenceDue>0{if !silenceEligible(s){return fmt.Errorf("silence without authored prerequisite")}}
 return nil
}
func silenceEligible(s State)bool{
 c:=s.Investigation
 // Only a training fixture exercises the mechanism. Tangier's actual
 // disclosure/confrontation prerequisites must be authored in G07.
 if c==nil||c.ID!=proofID{return false};return c.Findings["P03"].Verdict=="REFUTED"
}
func beatRequest(q string)string{
 switch strings.Join(words(q)," "){case "hint","give me a hint","i need a hint":return "hint";case "ask about the contradiction":return "silence"}
 return ""
}
func handlerHint(s State,tier int)string{
 c:=s.Investigation
 if c!=nil&&c.ID==monacoID&&s.Mission!=nil&&s.Mission.Status!="ACTIVE"{return "The viewing is not active. Review the contract status and debrief."};if c!=nil&&c.ID==monacoID&&missionRoute(s)!=""&&c.Reads["document-a"]&&c.Reads["document-b"]{return "You have an independent provenance route. Compare the two observed records and choose the recipient carefully."};if c==nil||c.Submitted!=""{return "There is no unfinished assessment. Open one from WHAXON when you're ready."}
 if coverage(s){return "The required evidence is complete. Review the report and confirm only when you're satisfied."}
 // Pick the currently incomplete task. Higher tiers add mechanical
 // guidance rather than disclosing unread content or final deductions.
 for _,src:=range caseSources(c){if src.Required&&!c.Reads[src.ID]{
  return []string{"Start with the authorized records, not a theory.","The Scope and Network views list records you are allowed to examine.","Read an independent record from the authorized network, then compare it with what you already have.","Open WHAXON → Scope, load the network, choose an authorized host and select Read on a record you have not examined."}[tier-1]
 }}
 for _,src:=range caseSources(c){if f,ok:=c.Findings[src.Finding];ok&&f.Verdict=="UNVALIDATED"{
  return []string{"An observation is not yet a conclusion.","Check whether the supporting records have been read.","Use Findings → Validate after reading independent supporting records.","If validation reports missing corroboration, return to Scope, read the remaining authorized records and validate the observation again."}[tier-1]
 }}
 d,_:=caseDef(c.ID);if d.Proof!=nil&&c.Proof==""{return []string{"The proof depends on exact bytes.","Compare the two independent fragments in their authored order.","Use the Proof tab to calculate the ordered composite digest.","Select the first and second observed fragments in their documented order, calculate and verify. No separator is inserted."}[tier-1]}
 return []string{"Preservation still matters.","Check which verified findings are not yet sealed.","Open Findings and seal each required verified record.","After sealing, preview the report and check the coverage status before confirmation."}[tier-1]
}
func handlerRequest(s *State,q string)(string,bool){
 kind:=beatRequest(q);if kind==""{return "",false}
 m:=ensureMarlowe(s)
 if kind=="hint"{if s.Investigation==nil||s.Investigation.Submitted!=""||coverage(*s){return handlerHint(*s,1),true};if m.Beat==nil||m.Beat.Attempt!=s.Investigation.Attempt{handlerProgress(s)};if m.Beat.Tier<4{m.Beat.Tier++};return handlerHint(*s,m.Beat.Tier),true}
 if !silenceEligible(*s)||s.Investigation.Submitted!=""{return "I cannot discuss a contradiction that has not been established in the current assessment.",true}
 if m.Beat==nil||m.Beat.Attempt!=s.Investigation.Attempt{handlerProgress(s)}
 b:=m.Beat;if b.SilenceObserved{return "We have already established the contradiction. Its cause is still unproven.",true}
 if b.SilenceDue==0&&s.TimeMS<=math.MaxInt64-3000{b.SilenceDue=s.TimeMS+3000}
 return "[Marlowe is typing…]",true
}
func handlerTick(s *State){
 m:=ensureMarlowe(s);c:=s.Investigation;if c==nil{return};if c.ID==monacoID&&s.Mission!=nil&&s.Mission.Status!="ACTIVE"{return}
 if m.Beat==nil||m.Beat.Attempt!=c.Attempt{handlerProgress(s)}
 b:=m.Beat
 if c.Submitted!=""{b.SilenceDue=0;return}
 if b.SilenceDue>0&&s.TimeMS>=b.SilenceDue{b.SilenceDue=0;b.SilenceObserved=true}
 if !m.Proactive||coverage(*s){return}
 due:=int((s.TimeMS-b.ProgressMS)/90000);if due>4{due=4};if due<=b.Tier{return}
 // At most one message per tick even after a large time advance.
 // The hint clock is independent of incidental casual conversation.
 b.Tier=due;marloweEvent(s,"case-hint",[]string{handlerHint(*s,due)},true)
}
