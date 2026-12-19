package engine

import("fmt";"strings")

const monacoID="m01-monaco"
const monacoRoot="/opt/bureau/monaco"
const monacoBudget int64=45*60*1000
const monacoBrief="VIOLETTA / THE MIDNIGHT AUCTION\nMonaco. A private auction is scheduled for midnight. A stolen Bureau archive is listed under a false provenance. Recover the genuine document before the sale. The catalog is not reliable. Compare independent records before deciding what to deliver. The WHAXON network hosts assigned fictional records. Scan the auction relay to discover linked services, then retrieve archive records or interview custodians. Quiet transfers consume time; burst transfers consume trace. Do not contact unassigned hosts. Accept the contract in WHAXON when ready."
type MissionState struct{
 ID,Status,Attempt,Outcome,Pending,Choice string
	BriefID string `json:",omitempty"`
	ElapsedMS int64
	BudgetMS int64 `json:",omitempty"`
 RecoveryCount int
 Heat int `json:",omitempty"`
 Violations int `json:",omitempty"`
 FailureReason string `json:",omitempty"`
 Operations *OperationsState `json:",omitempty"`
}
func monacoDefinition()CaseDefinition{
 return CaseDefinition{ID:monacoID,Title:"The Midnight Auction — Monaco",Root:monacoRoot,Version:1,Conclusion:"Independent records establish that the auction archive has conflicting provenance.",Hosts:[]CaseHost{
 {"auction.example","Auction records",true,[]string{"registry.example","archive.example"}},
 {"registry.example","Independent registry",true,[]string{"auction.example"}},
 {"archive.example","Assigned document archive",true,[]string{"auction.example"}},
 {"private.example","Unassigned private archive",false,nil},
 },Sources:[]CaseSource{
 {"document-a","archive.example",monacoRoot+"/lot17-a.txt","VIOLETTA / LOT 17\nTransfer authorization: internal Bureau approval B-417.\nArchive metadata: NIGHTINGALE\n","M01A","Lot 17 A records an internal transfer authorization.","archive-original","VERIFIED",[]string{"document-b"},true},
 {"document-b","archive.example",monacoRoot+"/lot17-b.txt","VIOLETTA / LOT 17\nTransfer authorization: external collector approval C-209.\nArchive metadata: PUBLIC-CATALOG\n","M01B","Lot 17 B records a conflicting external authorization.","catalog-copy","VERIFIED",[]string{"document-a"},true},
 {"seating","auction.example",monacoRoot+"/seating.txt","Private viewing seating register\nSeat 4: Bureau liaison, invitation B-417.\nSeat 9: collector representative, invitation C-209.\n","M01C","The seating register associates invitation B-417 with the Bureau liaison.","auction-seating","VERIFIED",[]string{"correspondence"},false},
 {"correspondence","registry.example",monacoRoot+"/correspondence.txt","Independent courier correspondence\nThe Bureau liaison requested the original authorization B-417 for lot 17. The collector received a catalog copy C-209.\n","M01D","Courier correspondence distinguishes original authorization from catalog copy.","courier-record","VERIFIED",[]string{"seating"},false},
 {"access-log","auction.example",monacoRoot+"/access-log.txt","Archive access record\nLot 17 A: original import B-417.\nLot 17 B: subsequent catalog export C-209.\n","M01E","The access record distinguishes the original import from the later export.","archive-access","VERIFIED",[]string{"time-register"},false},
 {"time-register","registry.example",monacoRoot+"/time-register.txt","Independent registry chronology\nOriginal intake: B-417, sequence 101.\nCatalog export: C-209, sequence 102.\n","M01F","Independent chronology corroborates the import/export sequence.","registry-clock","VERIFIED",[]string{"access-log"},false},
 }}
}
func offerMonaco(s *State)error{
 if s.Mission!=nil{return fmt.Errorf("Monaco contract already issued")}
	if s.Campaign==nil{s.Campaign=&CampaignState{Status:"ACTIVE",NextIndex:0,Flags:map[string]string{},Records:[]CampaignRecord{}}};if s.Campaign.Status!="ACTIVE"||s.Campaign.NextIndex!=0||s.Campaign.CurrentID!=""{return fmt.Errorf("Monaco can only begin a new campaign")}
 if s.Apps==nil{initApps(s)};if len(s.Apps.Mail)>60{return fmt.Errorf("mailbox needs four free slots for operational correspondence")}
 for _,m:=range s.Apps.Mail{if m.ID=="m01-brief"{return fmt.Errorf("briefing already exists")}}
 s.Mission=&MissionState{ID:monacoID,Status:"OFFERED"}
	s.Campaign.CurrentID=monacoID
 s.Apps.Mail=append(s.Apps.Mail,LocalMail{ID:"m01-brief",From:"bureau@bureau.example",To:"operative@bureau.example",Subject:"VIOLETTA — The Midnight Auction",Body:monacoBrief,Folder:"Inbox"})
 notice(s,"Secure Mail: operational contract VIOLETTA");return nil
}
func missionRoute(s State)string{
 c:=s.Investigation;if c==nil||c.ID!=monacoID{return ""}
 sealed:=map[string]bool{};for _,v:=range c.Seals{sealed[v.Record.Finding]=true}
 social:=sealed["M01C"]&&sealed["M01D"];forensic:=sealed["M01E"]&&sealed["M01F"]
 if social&&forensic{return "social and forensic"};if social{return "social"};if forensic{return "forensic"};return ""
}
func missionChoice(s State,choice string)(string,error){
 m,c:=s.Mission,s.Investigation
 if m==nil||m.Status!="ACTIVE"||c==nil||c.ID!=monacoID{return "",fmt.Errorf("active Monaco contract required")}
 switch choice{
 case "send-a":if !c.Reads["document-a"]{return "",fmt.Errorf("read the selected document first")};if c.Reads["document-b"]{return "handed-real",nil};return "gambled",nil
 case "send-b":if !c.Reads["document-a"]||!c.Reads["document-b"]{return "",fmt.Errorf("compare both documents before deliberately sending the catalog copy")};return "sent-decoy",nil
 case "leak-a":if !c.Reads["document-a"]{return "",fmt.Errorf("read the selected document first")};return "leaked",nil
 }
 return "",fmt.Errorf("unknown document decision")
}
func missionToken(s State,choice string)string{return caseDigest([]byte(s.Mission.Attempt+"\n"+choice+"\n"+report(s)))}
func missionAction(s *State,a Action)(string,error){
	if s.Mission!=nil&&s.Mission.ID!=monacoID{return campaignMissionAction(s,a)}
	if a.Kind=="campaign.status"{return caseJSON(campaignViewOf(*s)),nil}
	if a.Kind=="campaign.next"{return campaignNext(s)}
	if a.Kind=="campaign.side"{return campaignSide(s,a.Target)}
 if a.Kind=="mission.offer"{if e:=offerMonaco(s);e!=nil{return "",e};return "Formal contract delivered to Secure Mail.",nil}
 m:=s.Mission;if m==nil{return "",fmt.Errorf("no contract issued")}
 switch a.Kind{
	case "mission.status":return caseJSON(m),nil
	case "mission.options":return caseJSON(campaignOptions(monacoID)),nil
 case "mission.progress":return monacoProgressText(*s),nil
 case "mission.debrief":if a:=archivedMonaco(*s);a!=nil{return a.Report,nil};return missionDebrief(*s),nil
	case "mission.archive":if !a.Enabled{return "",fmt.Errorf("confirm operation archival")};if archivedMonaco(*s)!=nil{return "",fmt.Errorf("operation already archived")};route:=missionRoute(*s);if e:=closeMonacoArchive(s);e!=nil{return "",e};if s.Campaign!=nil{s.Campaign.Records=append(s.Campaign.Records,CampaignRecord{ID:monacoID,Attempt:m.Attempt,Outcome:m.Outcome,Status:m.Status,Route:route});s.Campaign.CurrentID="";s.Campaign.NextIndex=0};return "VIOLETTA closure archived. Previously observed evidence and decisions retained. Use campaign next to continue.",nil
 case "mission.connect":return missionConnect(s,a.Target)
 case "mission.accept":
  if !a.Enabled||m.Status!="OFFERED"{return "",fmt.Errorf("confirm the offered contract")}
  read:=false;for _,v:=range s.Apps.Mail{if v.ID=="m01-brief"&&v.Read{read=true}};if !read{return "",fmt.Errorf("read the formal briefing before accepting")}
  m.Status="ACTIVE";m.Attempt=a.ID;m.Operations=newOperations()
  if _,e:=investigate(s,Action{ID:a.ID,Kind:"whaxon.start",Target:monacoID});e!=nil{return "",e}
  monacoOrientation(s);return "VIOLETTA accepted. Scan the auction relay in WHAXON Network to discover assigned record services.",nil
 case "mission.preview":
  if _,e:=missionChoice(*s,a.Target);e!=nil{return "",e};m.Choice=a.Target;m.Pending=missionToken(*s,a.Target)
  return monacoDecisionPreview(*s,a.Target)+"\nConfirmation token: "+m.Pending,nil
 case "mission.confirm":
  if !a.Enabled||m.Pending==""||a.Text!=m.Pending||m.Pending!=missionToken(*s,m.Choice){return "",fmt.Errorf("preview again and explicitly confirm the current decision")}
  outcome,e:=missionChoice(*s,m.Choice);if e!=nil{return "",e};m.Outcome=outcome;m.Status="COMPLETED";m.Pending="";m.Choice="";if e:=operationReward(s);e!=nil{return "",e};missionOutcome(s)
  // Keep the investigation and evidence available. Do not fabricate a complete signed report.
  if s.Investigation!=nil{s.Investigation.Pending=""}
  notice(s,"VIOLETTA: decision recorded. Debrief available.");return "Contract decision recorded: "+outcome,nil
 case "mission.recover":
  if !a.Enabled||m.Status!="RECOVERY"||m.RecoveryCount>=1{return "",fmt.Errorf("no recovery window available")}
  m.Status="ACTIVE";m.ElapsedMS=0;m.RecoveryCount++;m.Heat=0;m.FailureReason="";if m.Operations!=nil{m.Operations.Trace=0;operationLog(m.Operations,"Recovery relay established; trace reset. Retrieved records retained.")};return "A delayed private viewing provides a final recovery window. Existing evidence is retained.",nil
 }
 return "",fmt.Errorf("unknown mission action")
}
func missionTick(s *State,delta int64){
	m:=s.Mission;if m==nil||m.Status!="ACTIVE"{return};if m.ID!=monacoID{campaignTick(s,delta);return};m.ElapsedMS+=delta
 if m.ElapsedMS>=monacoBudget{m.ElapsedMS=monacoBudget;missionSetback(s,"deadline")}
}
func validateMission(s State)error{
 m:=s.Mission;if m==nil{if s.Investigation!=nil&&s.Investigation.ID==monacoID{return fmt.Errorf("missing mission lifecycle")};return nil}
	if m.ID!=monacoID{if m.Operations!=nil{return fmt.Errorf("fictional relay belongs to Monaco")};return validateCampaignMission(s)}
 if m.ID!=monacoID||m.ElapsedMS<0||m.ElapsedMS>monacoBudget||m.RecoveryCount<0||m.RecoveryCount>1||m.Heat<0||m.Heat>3||m.Violations<0||m.Violations>6||m.Heat>m.Violations{return fmt.Errorf("invalid mission state")}
 if m.Status=="OFFERED"{if m.Attempt!=""||m.Outcome!=""||m.Pending!=""||m.Choice!=""||m.ElapsedMS!=0||m.RecoveryCount!=0||m.Heat!=0||m.Violations!=0||m.FailureReason!=""||m.Operations!=nil{ return fmt.Errorf("invalid offer") };return nil}
 if !validID(m.Attempt){return fmt.Errorf("invalid mission attempt")};if a:=archivedMonaco(s);a!=nil{v:=a.Closure;if s.Investigation!=nil&&s.Investigation.ID==monacoID||m.Status!=v.Status||m.Outcome!=v.Outcome||m.FailureReason!=v.Reason||m.Heat!=v.Heat||m.Violations!=v.Violations||m.RecoveryCount!=v.Recoveries||m.ElapsedMS!=v.ElapsedMS||(m.Operations!=nil&&m.Operations.Trace!=v.Trace||m.Operations==nil&&v.Trace!=0)||m.Pending!=""||m.Choice!=""{return fmt.Errorf("mission closure mismatch")};return nil};if s.Investigation==nil||s.Investigation.ID!=monacoID||s.Investigation.Attempt!=m.Attempt{return fmt.Errorf("mission investigation mismatch")}
 switch m.Status{case "ACTIVE":if m.ElapsedMS>=monacoBudget||m.Heat>=3||m.FailureReason!=""{return fmt.Errorf("expired contract")};case "RECOVERY":if m.RecoveryCount!=0||!validMissionSetback(m){return fmt.Errorf("invalid recovery")};case "FAILED":if m.RecoveryCount!=1||!validMissionSetback(m){return fmt.Errorf("invalid failure")};case "COMPLETED":switch m.Outcome{case "handed-real","sent-decoy","leaked","gambled":default:return fmt.Errorf("invalid outcome")};default:return fmt.Errorf("invalid mission status")}
 if m.Status!="COMPLETED"&&m.Outcome!=""{return fmt.Errorf("premature outcome")}
 if m.Pending!=""{if m.Status!="ACTIVE"||m.Pending!=missionToken(s,m.Choice){return fmt.Errorf("stale mission confirmation")}}else if m.Choice!=""{return fmt.Errorf("orphaned choice")}
 return nil
}
func invalidateMission(s *State){if m:=s.Mission;m!=nil&&m.Pending!=""&&m.Pending!=missionToken(*s,m.Choice){m.Pending="";m.Choice=""}}
func missionSessionBoundary(s *State){if s.Mission!=nil{s.Mission.Pending="";s.Mission.Choice=""}}
func missionDebrief(s State)string{
 m:=s.Mission;if m==nil{return ""};switch m.Outcome{case "handed-real":if missionRoute(s)==""{return "The original was delivered after comparing both versions; independent provenance remains incomplete."};return "The selected archive was supported by an independent route.";case "sent-decoy":return "You deliberately delivered the catalog copy after comparing both records.";case "leaked":return "You released the selected archive outside the Bureau channel.";case "gambled":return "The original was delivered before independent provenance was fully established."}
 if m.Status=="RECOVERY"||m.Status=="FAILED"{return "Viewing interrupted: "+m.FailureReason+". Previously read records and seals remain intact. "+coverageDebrief(s)};return strings.TrimSpace("Independent provenance route: "+missionRoute(s))
}
