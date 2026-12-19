package engine
import("fmt";"strings")
// Only the reducer's observed record flags determine the eligible dialogue.
func monacoQuestion(q string)string{
 switch strings.Join(words(q)," "){
 case "what is my objective","what should i do","how do i start","how do i compare documents":return "objective"
 case "what does the authorization mean","what does the approval mean","who authorized the sale":return "authorization"
 case "what does nightingale mean","what is nightingale","what is the archive metadata":return "metadata"
 case "which document should i send","which version should i deliver":return "choice"
 case "what happened to the auction","why did the viewing close":return "status"
 };return ""
}
func monacoAnswer(s State,q string)(string,bool){
 kind:=monacoQuestion(q);if kind==""||s.Mission==nil{return "",false}
 m,c:=s.Mission,s.Investigation
 if m.Status=="OFFERED"{return "Read the formal briefing in Secure Mail, then accept the contract when you're ready. Training is optional.",true}
 if c==nil||c.ID!=monacoID{return "The assigned records are not available in this assessment.",true}
 switch kind{
 case "objective":if m.Operations!=nil{return "Scan the auction relay in WHAXON Network to discover the archive and registry. Retrieve records using quiet or burst transfers, or interview the steward and courier. Compare independent accounts; validation and sealing preserve your reasoning.",true};return "Open WHAXON, load the authorized network, and read the records. Compare independent accounts; validation and sealing preserve your reasoning. You needn't use the terminal for those operations.",true
 case "authorization":
  if !c.Reads["document-a"]||!c.Reads["document-b"]{return "Compare the observed records before drawing conclusions about the approval. I'm not going to supply the contents of an unread document.",true}
  if missionRoute(s)==""{return "The two authorization records conflict. Corroborate their provenance independently before deciding what that means.",true}
  return "The independent records support the internal approval. That raises an uncomfortable question about the Bureau, but the identity and motive of the author are not established.",true
 case "metadata":
  if !c.Reads["document-a"]{return "We haven't established that metadata from an observed record. Read the assigned documents first.",true}
  return "NIGHTINGALE appears in the archive metadata you examined. A label isn't an identity. Preserve it; we don't yet know what it refers to.",true
 case "choice":
  if m.Status=="COMPLETED"{return "The decision is recorded. You can review the debrief, but not change the delivery.",true}
  return "That decision is yours. Compare the observed versions and independent records. Sending a document to the Bureau is not the same as releasing it elsewhere.",true
 case "status":
  if m.Status=="RECOVERY"||m.Status=="FAILED"{return missionDebrief(s),true}
  if m.Status=="COMPLETED"{return missionDebrief(s),true}
  return "The viewing is still open. Keep to the assigned scope and watch the contract clock.",true
 };return "",false
}
func monacoDecisionPreview(s State,choice string)string{
 file,recipient:="lot17-a.txt","Bureau"
 if choice=="send-b"{file="lot17-b.txt"};if choice=="leak-a"{recipient="Rival recipient (outside the agreed Bureau channel)"}
 route:=missionRoute(s);if route==""{route="not established"}
 comparison:="Both documents observed";if !s.Investigation.Reads["document-b"]{comparison="Comparison incomplete: only one document observed"}
 return fmt.Sprintf("Document: %s\nRecipient: %s\nComparison: %s\nIndependent provenance: %s\nThis fictional delivery is irreversible. Confirm only if intended.",file,recipient,comparison,route)
}
