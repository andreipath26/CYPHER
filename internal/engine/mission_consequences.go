
package engine

import "fmt"

// Denial is an accepted simulation event, not an authorized connection.
// Returning a normal result commits the penalty atomically with the receipt.
func missionConnect(s *State,host string)(string,error){
 m:=s.Mission
 if m==nil||m.Status!="ACTIVE"{return "",fmt.Errorf("active contract required")}
 d,_:=caseDef(monacoID)
 for _,h:=range d.Hosts{
  if h.ID==host&&h.Allowed{if o:=operations(*s);o!=nil{if !o.Discovered[host]{return "",fmt.Errorf("host not discovered; scan the auction relay before attempting access")};if !o.Scanned[host]{return "AUTHORIZED: "+h.Name+". Service directory not yet scanned. Use net scan "+host+" (or Scan services in WHAXON).",nil};return "AUTHORIZED: "+h.Name+". Directory cached; use net acquire SOURCE METHOD (or WHAXON).",nil};return "AUTHORIZED: "+h.Name+". Use WHAXON Network to examine assigned records.",nil}
 }
 m.Heat++;m.Violations++;m.Pending="";m.Choice=""
 notice(s,"VIOLETTA: fictional access denied; counterintelligence pressure increased.")
 if m.Heat>=3{missionSetback(s,"scope")}
 return fmt.Sprintf("DENIED: host outside assigned scope. No connection established. Heat %d/3. Status %s.",m.Heat,m.Status),nil
}
func validMissionSetback(m *MissionState)bool{
 // Empty reason retains compatibility with earlier deadline-only saves.
 return (m.FailureReason==""||m.FailureReason=="deadline")&&m.ElapsedMS==monacoBudget||m.FailureReason=="scope"&&m.Heat==3||m.FailureReason=="trace"&&m.Operations!=nil&&m.Operations.Trace==100
}
func missionSetback(s *State,reason string){
 m:=s.Mission;m.Pending="";m.Choice="";m.FailureReason=reason
 if m.RecoveryCount==0{m.Status="RECOVERY";monacoRecoveryMail(s,reason);notice(s,"VIOLETTA: viewing interrupted; delayed viewing available. Evidence retained.")}else{m.Status="FAILED";notice(s,"VIOLETTA: final viewing closed. Evidence retained for debrief.")}
 if ensureMarlowe(s).Proactive{
 line:="The viewing window has closed. Keep your records. We may have another opportunity."
 if reason=="scope"{line="You have attracted attention outside the agreed scope. Stop testing the perimeter. Your evidence is safe."};if reason=="trace"{line="The auction relay traced our activity. Let it cool after the recovery window opens. Your retrieved records are safe."}
 marloweEvent(s,"mission-setback",[]string{line},true)
 }
}
func missionOutcome(s *State){
 m:=s.Mission
 line,body:="",""
 switch m.Outcome{
 case "handed-real":line="You compared the records before making the decision. Good. Now we have to consider what that authorization means.";body="Document delivered after comparison of both versions. Retain the supporting records. A further assessment will be issued separately.";if missionRoute(*s)!=""{body="Document delivered with independent provenance established. Retain the supporting record chain. A further assessment will be issued separately."}
 case "sent-decoy":line="You've chosen to send the other version. I hope that was deliberate. Keep your reasoning and the original record.";body="Catalog copy delivered following comparison of both documents. Preserve the originals and your rationale. The delivery decision cannot be reversed."
 case "leaked":line="That was not the agreed recipient. We cannot recall a released document. Keep the custody record intact.";body="The selected record was released outside the assigned Bureau channel. Disclosure is irreversible. Retain the evidence and note the confidentiality consequence."
 case "gambled":line="You delivered a record before comparing both versions. Next time, make the decision on evidence rather than instinct.";body="Delivery occurred without comparison of both versions. Preserve what was observed and document the outstanding corroboration."
 }
 if m.Operations!=nil{body+=fmt.Sprintf("\n\nContract payment: %d credits.",m.Operations.Reward)};if line!=""&&ensureMarlowe(s).Proactive{marloweEvent(s,"mission-outcome",[]string{line},true)}
 if s.Apps!=nil&&len(s.Apps.Mail)<64{found:=false;for _,v:=range s.Apps.Mail{if v.ID=="m01-debrief"{found=true}};if !found{s.Apps.Mail=append(s.Apps.Mail,LocalMail{ID:"m01-debrief",From:"bureau@bureau.example",To:"operative@bureau.example",Subject:"VIOLETTA — operational debrief",Body:body,Folder:"Inbox"})}}
}
