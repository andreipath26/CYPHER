package engine

import("fmt";"strings")

// Campaign start is explicit so existing training profiles are not silently
// converted. The first operational briefing is delivered into Secure Mail.
func startCampaign(s *State,a Action)(string,error){
 if !a.Enabled{return "",fmt.Errorf("confirm campaign start")}
	if s.Campaign!=nil{return "",fmt.Errorf("campaign already started; use campaign status")}
 if s.Investigation!=nil&&s.Investigation.Submitted==""{return "",fmt.Errorf("finish the current assessment first")}
	s.Campaign=&CampaignState{Status:"ACTIVE",NextIndex:0,Flags:map[string]string{},Records:[]CampaignRecord{}}
 if err:=offerMonaco(s);err!=nil{return "",err}
	s.Campaign.CurrentID=monacoID
 if err:=seedMonacoContract(s);err!=nil{return "",err}
 return "Campaign started. Read your VIOLETTA briefing in Secure Mail.",nil
}
const monacoContractPath=Home+"/Contracts/VIOLETTA.txt"
func seedMonacoContract(s *State)error{
 if _,exists:=s.Files[monacoContractPath];exists{return fmt.Errorf("contract path already exists; move your existing file first")}
 s.Files[monacoContractPath]=Node{Owner:"root",Mode:0444,Text:monacoBrief,Modified:s.TimeMS}
 return nil
}
// A mission's operational correspondence has reserved capacity. Never evict
// player mail; ordinary outgoing mail must leave slots available.
func missionMailReserve(s State)int{
 if s.Mission==nil{return 4}
	if s.Mission.ID!=monacoID { if s.Mission.Status=="OFFERED"||s.Mission.Status=="ACTIVE"&&s.Mission.RecoveryCount==0{return 1};return 0 }
 reserved:=0
 for _,id:=range []string{"m01-orientation","m01-recovery","m01-debrief"}{
  found:=false;if s.Apps!=nil{for _,m:=range s.Apps.Mail{if m.ID==id{found=true}}}
  if !found{reserved++}
 }
 if s.Mission.Status=="COMPLETED"||s.Mission.Status=="FAILED"{return 0}
 return reserved
}
func monacoRecoveryMail(s *State,reason string){
 if s.Apps==nil||len(s.Apps.Mail)>=64{return}
 for _,m:=range s.Apps.Mail{if m.ID=="m01-recovery"{return}}
 body:="The scheduled viewing has ended. The organizer has authorized one delayed viewing. Retain the records already acquired; no evidence or notes need to be recreated."
 if reason=="scope"{body="The organizer suspended access following an attempt outside the assigned scope. One delayed viewing is available under the original restrictions. Previously acquired records remain available. No additional host is authorized."}
 if reason=="trace"{body="The auction relay was traced and access interrupted. A replacement relay has been authorized for one delayed viewing. Existing retrieved records and evidence remain available; use quiet transfers or rotate the relay to avoid renewed trace."}
 s.Apps.Mail=append(s.Apps.Mail,LocalMail{ID:"m01-recovery",From:"bureau@bureau.example",To:"operative@bureau.example",Subject:"VIOLETTA — revised viewing terms",Body:body,Folder:"Inbox"})
 notice(s,"Secure Mail: revised viewing terms")
}
// The report is intentionally distinct from the training certification.
func monacoAssessment(s State)string{
 c:=s.Investigation;var b strings.Builder
 b.WriteString("VIOLETTA / WORKING ASSESSMENT\n")
 if c==nil||c.ID!=monacoID{return b.String()+"No active Monaco investigation."}
 for _,src:=range caseSources(c){if f,ok:=c.Findings[src.Finding];ok{fmt.Fprintf(&b,"%s [%s] %s\n",f.ID,f.Verdict,f.Observation)}}
 b.WriteString("\n"+monacoProgressText(s))
 if c.Hypothesis!=""{b.WriteString("\nPlayer hypothesis (unverified): "+c.Hypothesis)}
 b.WriteString("\nThis working assessment is not a signed report or delivery authorization.")
 return b.String()
}
