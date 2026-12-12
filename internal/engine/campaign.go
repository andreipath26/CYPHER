package engine

import (
	"fmt"
	"path"
	"strings"
)

// Campaign state is part of the checksummed profile save. It contains only
// authored IDs and player decisions; generated dialogue cannot mutate it.
type CampaignState struct {
	Status string
	CurrentID string
	NextIndex int
	Optional bool
	Records []CampaignRecord
	Ending string
	Flags map[string]string
}

type CampaignRecord struct {
	ID, Attempt, Outcome, Route, Choice string
	Status string
}

type campaignOperationSpec struct {
	ID, Slug, Title, Location, Brief, Conclusion string
	BudgetMS int64
	Sources []campaignSourceSpec
	Routes [][]string
	SupplementalRoutes [][]string
	Choices []campaignChoiceSpec
	RequireAllRoutes bool
	Final bool
	Reveal string
	Optional bool
}
type campaignSourceSpec struct {
	ID, Host, File, Text, Finding, Observation, Origin string
}
type campaignChoiceSpec struct { ID, Label, Outcome string }
type campaignChoiceView struct { ID, Label, Outcome string; Enabled bool; Reason string `json:",omitempty"` }
type campaignView struct {
	Status string
	CurrentID string
	NextIndex int
	NextID string
	Records []CampaignRecord
	Ending string
	Optional bool
	AvailableOptional []string
}

func campaignOperations() []campaignOperationSpec {
	out := make([]campaignOperationSpec, 0, len(g07Operations)+len(g08Operations)+len(optionalOperations))
	out = append(out, g07Operations...)
	out = append(out, g08Operations...)
	out = append(out, optionalOperations...)
	return out
}
func campaignMainOperations() []campaignOperationSpec {
	out := make([]campaignOperationSpec, 0, len(g07Operations)+len(g08Operations))
	out = append(out, g07Operations...)
	out = append(out, g08Operations...)
	return out
}
func campaignOperation(id string) (campaignOperationSpec, bool) {
	for _, op := range campaignOperations() { if op.ID == id { return op, true } }
	return campaignOperationSpec{}, false
}
func isCampaignOperation(id string) bool { _, ok := campaignOperation(id); return ok }
func campaignDefinition(op campaignOperationSpec) CaseDefinition {
	root := "/opt/bureau/" + op.ID
	d := CaseDefinition{ID: op.ID, Title: op.Title + " — " + op.Location, Root: root, Version: 1, Conclusion: op.Conclusion}
	hosts := map[string]bool{}
	required := map[string]bool{}
	allRoutes:=append(append([][]string{},op.Routes...),op.SupplementalRoutes...)
	for _, route := range allRoutes { for _, id := range route { required[id] = true } }
	for _, src := range op.Sources {
		if !hosts[src.Host] { hosts[src.Host] = true; d.Hosts = append(d.Hosts, CaseHost{ID: src.Host, Name: strings.TrimSuffix(strings.ReplaceAll(src.Host, ".", " "), " example"), Allowed: true}) }
	}
	// A deliberately out-of-scope fictional host makes scope enforcement
	// available consistently without exposing any real network capability.
	blocked := "unassigned-" + strings.TrimPrefix(op.ID, "m") + ".example"
	d.Hosts = append(d.Hosts, CaseHost{ID: blocked, Name: "Unassigned archive", Allowed: false})
	for i := range d.Hosts { for j := range d.Hosts { if i != j { d.Hosts[i].Links = append(d.Hosts[i].Links, d.Hosts[j].ID) } } }
	for _, src := range op.Sources {
		var pair []string
		for _, route := range allRoutes { for _, id := range route { if id == src.ID { pair = route } } }
		deps := make([]string, 0, 1)
		for _, id := range pair { if id != src.ID { deps = append(deps, id) } }
		d.Sources = append(d.Sources, CaseSource{ID:src.ID, Host:src.Host, Path:path.Join(root,src.File), Text:src.Text, Finding:src.Finding, Observation:src.Observation, Origin:src.Origin, Verdict:"VERIFIED", Requires:deps, Required:op.Optional && required[src.ID]})
	}
	return d
}
func operationForCase(id string) (campaignOperationSpec, bool) { return campaignOperation(id) }

func campaignDefinitions() []CaseDefinition {
	ops := campaignOperations(); out := make([]CaseDefinition, 0, len(ops))
	for _, op := range ops { out = append(out, campaignDefinition(op)) }
	return out
}

func campaignViewOf(s State) campaignView {
	v := campaignView{Status:"NOT_STARTED"}
	if s.Campaign == nil { return v }
	c := s.Campaign; v.Status=c.Status; v.CurrentID=c.CurrentID; v.NextIndex=c.NextIndex; v.Records=append([]CampaignRecord(nil), c.Records...); v.Ending=c.Ending; v.Optional=c.Optional
	main := campaignMainOperations(); if c.NextIndex < len(main) { v.NextID=main[c.NextIndex].ID }
	for _, op := range optionalOperations { if campaignSideUnlocked(c, op.ID) { v.AvailableOptional=append(v.AvailableOptional, op.ID) } }
	return v
}
func campaignSideUnlocked(c *CampaignState, id string) bool {
	if c == nil { return false }
	for _, record := range c.Records { if record.ID == id && record.Status == "COMPLETED" { return false } }
	switch id {
	case "side-01": return c.Status == "ACTIVE" && c.NextIndex >= 0
	case "side-03": return c.Status == "ACTIVE" && c.NextIndex >= 2
	case "side-06": return c.Status == "ACTIVE" && c.NextIndex >= 3
	case "side-11": return c.Status == "ACTIVE" && c.NextIndex >= 6
	case "side-16": return c.Status == "ACTIVE" && c.NextIndex >= 10
	case "side-25": return c.Status == "COMPLETE"
	default: return false
	}
}
func campaignAction(s *State,a Action)(string,error){
	switch a.Kind{
	case "campaign.status":return caseJSON(campaignViewOf(*s)),nil
	case "campaign.next":return campaignNext(s)
	case "campaign.side":return campaignSide(s,a.Target)
	}
	return "",fmt.Errorf("unknown campaign action")
}
func validateCampaign(s State)error {
	c:=s.Campaign;if c==nil{return nil}
	if c.Status!="ACTIVE"&&c.Status!="COMPLETE"||c.NextIndex<0||c.NextIndex>len(campaignMainOperations())||len(c.Records)>MaxArchivedCases||c.Flags==nil{return fmt.Errorf("invalid campaign state")}
	main:=campaignMainOperations();expected:=0;seen:=map[string]bool{};lastMain:=-1;finalSeen:=false;finalOutcome:=""
	for _,r:=range c.Records {
		if !validID(r.Attempt)||seen[r.Attempt]||r.Status!="COMPLETED"&&r.Status!="FAILED"{return fmt.Errorf("invalid campaign record")};seen[r.Attempt]=true
		if r.ID==monacoID {if expected!=0||r.Status!="COMPLETED"&&r.Status!="FAILED"{return fmt.Errorf("invalid Monaco campaign record")};continue}
		op,ok:=campaignOperation(r.ID);if !ok{return fmt.Errorf("unknown campaign record")}
		if op.Optional {continue}
		idx:=-1;for i,v:=range main{if v.ID==r.ID{idx=i;break}}
		if idx<0||idx<=lastMain||idx!=expected{return fmt.Errorf("campaign records out of order")};if r.Status=="COMPLETED"{lastMain=idx;expected++}
		if op.Final {finalSeen=true;finalOutcome=r.Outcome;if r.Status!="COMPLETED"||r.Outcome!="ending-bureau"&&r.Outcome!="ending-kessler"&&r.Outcome!="ending-arctic-walk"{return fmt.Errorf("invalid Arctic ending record")}}
		if r.Status=="COMPLETED" {choice:=choiceByID(op,r.Choice);if choice.ID==""||choice.Outcome!=r.Outcome{return fmt.Errorf("campaign decision record mismatch")}}
	}
	if c.NextIndex!=expected{return fmt.Errorf("campaign index does not match archived operations")}
	if c.Status=="COMPLETE" { if c.NextIndex!=len(main)||!finalSeen||c.Ending!=finalOutcome{return fmt.Errorf("completed campaign lacks its final archived ending")} } else if c.Ending!=""||finalSeen{return fmt.Errorf("active campaign contains a final ending")}
	if c.CurrentID=="" {if s.Mission!=nil {if s.Mission.ID!=monacoID||archivedMonaco(s)==nil{return fmt.Errorf("campaign mission is missing from campaign state")};found:=false;for _,r:=range c.Records{if r.ID==monacoID&&r.Attempt==s.Mission.Attempt&&r.Status==s.Mission.Status&&r.Outcome==s.Mission.Outcome{found=true}};if !found{return fmt.Errorf("archived Monaco campaign record is missing")}};if s.Investigation!=nil&&isCampaignOperation(s.Investigation.ID){return fmt.Errorf("campaign investigation has no active operation")};if c.Status=="COMPLETE"&&c.NextIndex!=len(main){return fmt.Errorf("campaign ended before its final operation")};return nil}
	if s.Mission==nil||s.Mission.ID!=c.CurrentID{return fmt.Errorf("campaign current operation mismatch")}
	if c.CurrentID==monacoID {if c.Optional||c.NextIndex!=0||expected!=0{return fmt.Errorf("invalid Monaco campaign position")};return nil}
	op,ok:=campaignOperation(c.CurrentID);if !ok||c.Optional!=op.Optional{return fmt.Errorf("invalid current campaign operation")}
	if !op.Optional&& (c.NextIndex>=len(main)||main[c.NextIndex].ID!=op.ID){return fmt.Errorf("current operation is out of sequence")}
	if op.Optional&&!campaignSideUnlocked(c,op.ID){return fmt.Errorf("optional operation is not unlocked")}
	return nil
}
func validateCampaignMission(s State)error {
	m:=s.Mission;if m==nil{return nil};op,ok:=campaignOperation(m.ID);if !ok||s.Campaign==nil||s.Campaign.CurrentID!=m.ID||m.BudgetMS!=op.BudgetMS||m.ElapsedMS<0||m.ElapsedMS>op.BudgetMS||m.Heat<0||m.Heat>3||m.Violations<m.Heat||m.Violations>6||m.RecoveryCount<0||m.RecoveryCount>1{return fmt.Errorf("invalid campaign mission")}
	if m.Status=="OFFERED" {found:=false;if s.Apps!=nil{for _,msg:=range s.Apps.Mail{if msg.ID==m.BriefID&&m.BriefID!=""{found=true}}};if !found||m.Attempt!=""||m.Outcome!=""||m.Pending!=""||m.Choice!=""||m.ElapsedMS!=0||m.RecoveryCount!=0||m.Heat!=0||m.Violations!=0||m.FailureReason!=""||s.Investigation!=nil{return fmt.Errorf("invalid campaign offer")};return nil}
	if !validID(m.Attempt)||s.Investigation==nil||s.Investigation.ID!=m.ID||s.Investigation.Attempt!=m.Attempt||s.Investigation.Submitted!=""{return fmt.Errorf("campaign investigation mismatch")}
	switch m.Status {
	case "ACTIVE":if m.ElapsedMS>=op.BudgetMS||m.Heat>=3||m.FailureReason!=""||m.Outcome!=""{return fmt.Errorf("invalid active operation")}
	case "RECOVERY":if m.RecoveryCount!=0||m.FailureReason!="scope"&&m.FailureReason!="deadline"||m.FailureReason=="scope"&&m.Heat!=3||m.FailureReason=="deadline"&&m.ElapsedMS!=op.BudgetMS||m.Outcome!=""{return fmt.Errorf("invalid campaign recovery")}
	case "FAILED":if m.RecoveryCount!=1||m.FailureReason!="scope"&&m.FailureReason!="deadline"||m.Outcome!=""{return fmt.Errorf("invalid campaign failure")}
	case "COMPLETED":choice:=choiceByID(op,m.Choice);if m.Outcome==""||choice.ID==""||choice.Outcome!=m.Outcome||m.Pending!=""||m.FailureReason!=""||m.Heat>=3||m.ElapsedMS>=op.BudgetMS{return fmt.Errorf("invalid campaign completion")}
	default:return fmt.Errorf("unknown campaign mission status")
	}
	if m.Pending!="" {if m.Status!="ACTIVE"||choiceByID(op,m.Choice).ID==""||m.Pending!=missionToken(s,m.Choice){return fmt.Errorf("invalid campaign decision preview")}} else if m.Status=="ACTIVE"&&m.Choice!="" {return fmt.Errorf("orphaned campaign decision")}
	return nil
}
func campaignNext(s *State) (string,error) {
	c:=s.Campaign
	if c==nil || c.Status!="ACTIVE" { return "",fmt.Errorf("start the campaign first") }
	if c.CurrentID!="" || s.Mission!=nil&&archivedMonaco(*s)==nil || s.Investigation!=nil { return "",fmt.Errorf("archive the current operation before continuing") }
	main:=campaignMainOperations()
	if c.NextIndex>=len(main) { return "",fmt.Errorf("the campaign has reached its final operation") }
	op:=main[c.NextIndex]
	if len(s.CaseArchive)>=MaxArchivedCases { return "",fmt.Errorf("case archive full") }
	if err:=issueCampaignOperation(s,op,false); err!=nil { return "",err }
	return fmt.Sprintf("Campaign contract issued: %s (%s). Read its Secure Mail briefing before accepting.",op.Title,op.Location),nil
}
func campaignSide(s *State,id string)(string,error) {
	c:=s.Campaign
	if c==nil || c.Status!="ACTIVE"&&c.Status!="COMPLETE" { return "",fmt.Errorf("start the campaign before requesting an optional operation") }
	if c.CurrentID!="" || s.Mission!=nil&&archivedMonaco(*s)==nil || s.Investigation!=nil { return "",fmt.Errorf("finish or archive the current operation first") }
	op,ok:=campaignOperation(id); if !ok || !op.Optional { return "",fmt.Errorf("unknown optional operation") }
	if !campaignSideUnlocked(c,id) { return "",fmt.Errorf("optional operation is not unlocked yet") }
	for _,r:=range c.Records { if r.ID==id && r.Status=="COMPLETED" { return "",fmt.Errorf("optional operation already completed") } }
	if err:=issueCampaignOperation(s,op,true); err!=nil { return "",err }
	return fmt.Sprintf("Optional operation issued: %s. It will not advance the main campaign.",op.Title),nil
}
func issueCampaignOperation(s *State,op campaignOperationSpec,optional bool)error {
	if s.Apps==nil { initApps(s) }; if len(s.Apps.Mail)>60 { return fmt.Errorf("mailbox needs room for operational correspondence") }
	if s.Campaign==nil { return fmt.Errorf("campaign state is missing") }
	s.Campaign.CurrentID=op.ID; s.Campaign.Optional=optional
	s.Mission=&MissionState{ID:op.ID,Status:"OFFERED",BudgetMS:op.BudgetMS}
	mailID:=campaignBriefMailID(op.ID);suffix:=2
	for {exists:=false;for _,msg:=range s.Apps.Mail{if msg.ID==mailID{exists=true;break}};if !exists{break};mailID=campaignBriefMailID(op.ID)+"-"+fmt.Sprint(suffix);suffix++}
	s.Mission.BriefID=mailID
	context:=campaignContext(s.Campaign,op.ID)
	body:=op.Brief
	if context!="" { body += "\n\nCampaign file: "+context }
	if old,exists:=s.Files[Home+"/Contracts/"+op.Slug+".txt"]; exists && (old.Directory||old.Text!=body) { return fmt.Errorf("contract path already exists with different contents; move your existing file first") }
	s.Apps.Mail=append(s.Apps.Mail,LocalMail{ID:mailID,From:"bureau@bureau.example",To:"operative@bureau.example",Subject:op.ID+" — "+op.Title,Body:body,Folder:"Inbox"})
	s.Files[Home+"/Contracts/"+op.Slug+".txt"]=Node{Owner:"root",Mode:0444,Text:body,Modified:s.TimeMS}
	notice(s,"Secure Mail: operational contract "+op.Title)
	return nil
}
func campaignBriefMailID(id string) string { return strings.ReplaceAll(id,".","-")+"-brief" }
func campaignContext(c *CampaignState,next string) string {
	if c==nil { return "" }
	var out []string
	// Make the latest completed decision visible in the next operation's formal
	// briefing. The callback is authored per choice and derived from the
	// immutable campaign record, so saves remain the source of truth and no
	// generated dialogue can invent or mutate a consequence.
	for i:=len(c.Records)-1;i>=0;i-- {
		r:=c.Records[i]
		if r.Status=="COMPLETED" { if note:=campaignCallback(r); note!="" { out=append(out,"Prior operation callback: "+note) }; break }
	}
	if next=="m30-arctic-station" && c.Flags["pryce-betrayal"]!="" { out=append(out,"Earlier verified records establish the reason to question Pryce; the station confession still requires independent corroboration.") }
	if next=="m25-insurance-policy" && c.Flags["vance-disclosure"]!="" { out=append(out,"The independent review establishes that Vance's earlier operation had prior authorization, but the signatory remains sealed. Do not assign the decision to anyone without a released record.") }
	if next=="side-25" { switch c.Ending { case "ending-bureau":out=append(out,"The sealed campaign evidence was delivered to the Bureau custodian. The source asks that no further identity disclosure be made.");case "ending-kessler":out=append(out,"The sealed campaign evidence was sent through Kessler's authenticated channel. The Bureau has not received the packet.");case "ending-arctic-walk":out=append(out,"You left the station without sending a message. The evidence remains sealed in your local archive.") } }
	return strings.Join(out,"\n")
}

// campaignCallback describes the immediate, bounded consequence of a
// confirmed choice. It never asserts facts beyond the selected outcome and
// the already-authored case conclusion. A callback is delivered with the
// next contract, giving every choice a visible follow-through without
// multiplying the campaign into unbounded branches.
func campaignCallback(r CampaignRecord) string {
	switch r.ID {
	case monacoID:
		switch r.Outcome {
		case "handed-real": return "The Bureau receipt confirms the original VIOLETTA document was delivered; its authorization metadata remains under review."
		case "sent-decoy": return "The Bureau receipt confirms the catalog copy was delivered; the archive retains the distinction between that copy and the original."
		case "leaked": return "A rival acknowledged receipt of the released document. The Bureau has not received it, and the disclosure is recorded."
		case "gambled": return "The original was delivered before the comparison copy was read; the report records that unresolved verification choice."
		}
	case "m02-false-provenance":
		switch r.Outcome { case "intermediary-reported": return "The Geneva custody trail was reported with Aster Vale identified as intermediary; beneficial ownership remains unestablished."; case "qualified-report": return "The Geneva trail was submitted with the ownership caveat preserved, so no beneficial owner is attributed." }
	case "m04-glass-envelope":
		switch r.Outcome { case "pelican-documented": return "PELICAN was entered as the supported route reference with the courier trail retained."; case "pelican-held": return "The PELICAN reference remains provisional in the handoff record pending the requested second review." }
	case "m05-port-of-call":
		switch r.Outcome { case "shipment-preserved": return "The complete custody record was preserved and a follow-up manifest requested."; case "movement-summary-sent": return "The client received only the bounded movement summary; the full custody record remains in the archive." }
	case "m07-missing-container":
		switch r.Outcome { case "tangier-lead-sent": return "The corroborated Tangier lead was sent with the independent arrival record attached."; case "identifier-withheld": return "The container identifier was withheld from the handoff until arrival confirmation; the evidence remains archived." }
	case "m08-tangier-shipment":
		switch r.Outcome { case "pelican-documented": return "The Tangier shipment and image were documented for review; no personal attribution was made from the equipment token."; case "marlowe-confronted": return "Marlowe's response to the observed equipment records is preserved alongside the shipment evidence." }
	case "m09-dead-letter":
		switch r.Outcome { case "contact-route-preserved": return "The controlled reply route remains available in the archive; no reply is treated as delivered until a receipt exists."; case "packet-left-sealed": return "The packet remains sealed and only its documented existence was reported." }
	case "m10-the-mirror":
		switch r.Outcome { case "alteration-recorded": return "The deliberate alteration was recorded, while responsibility remains explicitly unresolved."; case "attribution-deferred": return "Both source copies were retained and attribution was deferred; neither version was silently discarded." }
	case "m13-black-register":
		switch r.Outcome { case "forgery-sealed": return "The supported forgery finding was sealed with attribution reserved for further evidence."; case "suspect-escalated": return "The named suspect was escalated despite incomplete attribution; the record marks that uncertainty for review." }
	case "m15-proof-of-life":
		switch r.Outcome { case "kessler-channel-open": return "The authenticated Kessler channel was opened; the preserved proof remains independently available."; case "channel-proof-retained": return "The proof was retained without opening direct contact; the channel remains unused." }
	case "m16-vienna-fixer":
		switch r.Outcome { case "vienna-met": return "Kessler's testimony and the independently corroborated trail are preserved together."; case "vienna-recorded": return "The corroborated Vienna record is preserved without a face-to-face account from Kessler." }
	case "m18-glass-house":
		switch r.Outcome { case "witness-protected": return "The approved redacted index was sent; the witness remains unnamed in the distribution copy."; case "review-delayed": return "The index remains on hold pending renewed authorization; no restricted witness identity was released." }
	case "m25-insurance-policy":
		switch r.Outcome { case "custody-secured": return "Both evidence copies were sealed through separate channels; the authorized recipient choice remains open."; case "custody-exposed": return "The packet was released before the second custody receipt; the incomplete chain is recorded for the final review." }
	case "m30-arctic-station":
		switch r.Outcome { case "ending-bureau": return "The sealed evidence was delivered to the Bureau custodian; no copy was sent to Kessler."; case "ending-kessler": return "The sealed evidence was sent through Kessler's authenticated channel; the Bureau received no copy."; case "ending-arctic-walk": return "No message was sent; the evidence remains sealed in the local archive." }
	case "side-01":
		switch r.Outcome { case "profile-restored": return "The approved workstation revision was restored; the incomplete export remains distinguishable in the audit trail."; case "copy-quarantined": return "The incomplete export was quarantined without replacing the approved revision." }
	case "side-03":
		switch r.Outcome { case "catalogue-corrected": return "The duplicate catalogue row was merged while the original accession and image history remain traceable."; case "duplicate-documented": return "Both catalogue rows remain visible with a correction note; the archive still records one physical object." }
	case "side-06":
		switch r.Outcome { case "transit-corrected": return "The transit record now reflects the corroborated berth and seal history."; case "audit-referred": return "The mismatch was referred for a bounded audit without implying contraband or a broken seal." }
	case "side-11":
		switch r.Outcome { case "caption-corrected": return "The caption correction is attached to the original image provenance."; case "caption-qualified": return "The original caption remains visible with an appended provenance correction." }
	case "side-16":
		switch r.Outcome { case "prototype-retained": return "The verified offline prototype archive was retained; no host installation or network use is authorized."; case "prototype-rejected": return "The package was rejected and its review trail retained; no executable was installed." }
	case "side-25":
		switch r.Outcome { case "delivery-status-confirmed": return "The bounded report confirms queue status only and does not infer why the recipient stayed silent."; case "copy-withdrawn": return "The source's report copy was withdrawn; the sealed archive preserves the limited delivery finding." }
	}
	return ""
}
func campaignOptions(id string) []campaignChoiceSpec {
	if id==monacoID { return []campaignChoiceSpec{{"send-a","Deliver document A to Bureau","handed-real"},{"send-b","Deliver document B to Bureau","sent-decoy"},{"leak-a","Release document A to a rival","leaked"},{"gamble","Deliver A without reading B","gambled"}} }
	op,ok:=campaignOperation(id); if !ok { return nil }; return append([]campaignChoiceSpec(nil),op.Choices...)
}
func campaignOptionsFor(s State,id string) []campaignChoiceView {
	op,ok:=campaignOperation(id);if !ok{return nil}
	choices:=campaignOptions(id);out:=make([]campaignChoiceView,0,len(choices))
	for _,choice:=range choices {
		v:=campaignChoiceView{ID:choice.ID,Label:choice.Label,Outcome:choice.Outcome,Enabled:campaignCoverage(s,op)}
		if !v.Enabled {v.Reason="Seal the independent records for a sufficient evidence route."}
		if op.ID=="m08-tangier-shipment"&&choice.ID=="confront-marlowe"&&!routeSealed(s,op,2) {v.Enabled=false;v.Reason="Seal the Tangier photo metadata and equipment issue records before confronting Marlowe."}
		out=append(out,v)
	}
	return out
}
func campaignRoute(s State,op campaignOperationSpec) string {
	if s.Investigation==nil || s.Investigation.ID!=op.ID { return "" }
	sealed:=map[string]bool{}; for _,v:=range s.Investigation.Seals { sealed[v.Record.Artifact]=true }
	count:=0; names:=[]string{}
	for i,route:=range op.Routes {
		ok:=len(route)>0; for _,id:=range route { ok=ok&&sealed[id] }
		if ok { count++; names=append(names,fmt.Sprintf("route %d",i+1)) }
	}
	if op.RequireAllRoutes && count!=len(op.Routes) { return "" }
	if count==0 { return "" }
	return strings.Join(names," + ")
}
func campaignCoverage(s State,op campaignOperationSpec) bool { return campaignRoute(s,op)!="" }
func campaignMissionAction(s *State,a Action)(string,error) {
	m:=s.Mission; if m==nil { return "",fmt.Errorf("no active contract") }
	op,ok:=campaignOperation(m.ID); if !ok { return "",fmt.Errorf("unknown campaign operation") }
	c:=s.Investigation
	switch a.Kind {
	case "mission.options": return caseJSON(campaignOptionsFor(*s,m.ID)),nil
	case "mission.status": return caseJSON(struct{Mission *MissionState; Title,Location string; Campaign campaignView}{m,op.Title,op.Location,campaignViewOf(*s)}),nil
	case "mission.progress": return campaignProgress(*s,op),nil
	case "mission.debrief": return campaignDebrief(*s,op),nil
	case "mission.accept":
		if !a.Enabled || m.Status!="OFFERED" || s.Campaign==nil || s.Campaign.CurrentID!=m.ID { return "",fmt.Errorf("confirm the offered campaign contract") }
		read:=false; for _,mail:=range s.Apps.Mail { if mail.ID==m.BriefID&&mail.Read { read=true } }; if !read { return "",fmt.Errorf("read the formal briefing before accepting") }
		m.Status="ACTIVE"; m.Attempt=a.ID
		if _,err:=investigate(s,Action{ID:a.ID,Kind:"whaxon.start",Target:m.ID}); err!=nil { return "",err }
		notice(s,"Campaign operation active: "+op.Title)
		return op.Title+" accepted. Review authorized records in WHAXON.",nil
	case "mission.connect": return campaignConnect(s,a.Target)
	case "mission.preview":
		if _,err:=campaignChoice(*s,a.Target);err!=nil{return "",err}; m.Choice=a.Target;m.Pending=missionToken(*s,a.Target)
		choice:=choiceByID(op,a.Target)
		return fmt.Sprintf("Decision preview\nOperation: %s\nChoice: %s\nOutcome: %s\nIndependent evidence route: %s\nConfirmation token: %s",op.Title,choice.Label,choice.Outcome,campaignRoute(*s,op),m.Pending),nil
	case "mission.confirm":
		if !a.Enabled||m.Pending==""||a.Text!=m.Pending||m.Pending!=missionToken(*s,m.Choice){return "",fmt.Errorf("preview again and explicitly confirm the current decision")}
		choice,err:=campaignChoice(*s,m.Choice);if err!=nil{return "",err};m.Outcome=choice.Outcome;m.Status="COMPLETED";m.Pending="";campaignOutcome(s,op,choice)
		if c!=nil { c.Pending="" }; notice(s,"Campaign decision recorded: "+op.Title)
		if op.Final&&choice.Outcome=="ending-arctic-walk" { return "No message. Nothing happens.",nil }
		return "Campaign decision recorded: "+choice.Outcome,nil
	case "mission.recover":
		if !a.Enabled||m.Status!="RECOVERY"||m.RecoveryCount>=1{return "",fmt.Errorf("no recovery window available")}
		recoveryID:=campaignRecoveryMailID(m);found,read:=false,false;if s.Apps!=nil{for i:=range s.Apps.Mail{if s.Apps.Mail[i].ID==recoveryID{found=true;read=s.Apps.Mail[i].Read}}};if !found||!read{return "",fmt.Errorf("read the revised viewing terms in Secure Mail before recovering")}
		m.Status="ACTIVE";m.ElapsedMS=0;m.RecoveryCount++;m.Heat=0;m.FailureReason="";return "A revised viewing is available. Previously observed evidence remains intact.",nil
	case "mission.archive":
		if !a.Enabled || (m.Status!="COMPLETED"&&m.Status!="FAILED") { return "",fmt.Errorf("confirm archival of a completed or failed operation") }
		if err:=archiveCampaignOperation(s,op);err!=nil{return "",err}
		return "Operation archived with observed evidence and decision history. Continue when ready.",nil
	}
	return "",fmt.Errorf("unsupported campaign action")
}
func choiceByID(op campaignOperationSpec,id string) campaignChoiceSpec { for _,c:=range op.Choices { if c.ID==id{return c} }; return campaignChoiceSpec{} }
func campaignChoice(s State,id string)(campaignChoiceSpec,error) {
	m:=s.Mission; if m==nil||m.Status!="ACTIVE"||s.Investigation==nil||s.Investigation.ID!=m.ID { return campaignChoiceSpec{},fmt.Errorf("active campaign operation required") }
	op,ok:=campaignOperation(m.ID);if !ok{return campaignChoiceSpec{},fmt.Errorf("unknown campaign operation")}
	choice:=choiceByID(op,id);if choice.ID==""{return campaignChoiceSpec{},fmt.Errorf("unknown operation decision")}
	if !campaignCoverage(s,op) { return campaignChoiceSpec{},fmt.Errorf("seal one independently sufficient evidence route before choosing an outcome") }
	if op.ID=="m08-tangier-shipment"&&id=="confront-marlowe"&&!routeSealed(s,op,2){return campaignChoiceSpec{},fmt.Errorf("read, validate, and seal the observed image metadata and equipment issue records before confronting Marlowe")}
	return choice,nil
}
func routeSealed(s State,op campaignOperationSpec,index int)bool {
	if index<0||index>=len(op.Routes)||s.Investigation==nil{return false};sealed:=map[string]bool{};for _,v:=range s.Investigation.Seals{sealed[v.Record.Artifact]=true};for _,id:=range op.Routes[index]{if !sealed[id]{return false}};return true
}
func supplementalRouteSealed(s State,op campaignOperationSpec,index int)bool {
	if index<0||index>=len(op.SupplementalRoutes)||s.Investigation==nil{return false};sealed:=map[string]bool{};for _,v:=range s.Investigation.Seals{sealed[v.Record.Artifact]=true};for _,id:=range op.SupplementalRoutes[index]{if !sealed[id]{return false}};return true
}
func campaignConnect(s *State,host string)(string,error) {
	m:=s.Mission;if m==nil||m.Status!="ACTIVE"{return "",fmt.Errorf("active contract required")}
	d,ok:=caseDef(m.ID);if !ok{return "",fmt.Errorf("unknown operation scope")}
	for _,h:=range d.Hosts{if h.ID==host&&h.Allowed{return "AUTHORIZED: "+h.Name+". Use WHAXON Network to read the fictional records.",nil}}
	m.Heat++;m.Violations++;m.Pending="";m.Choice="";notice(s,"Fictional access denied; counterintelligence pressure increased.")
	if m.Heat>=3 { campaignSetback(s,"scope") }
	return fmt.Sprintf("DENIED: host outside assigned scope. No connection established. Heat %d/3. Status %s.",m.Heat,m.Status),nil
}
func campaignSetback(s *State,reason string) {
	m:=s.Mission;m.Pending="";m.Choice="";m.FailureReason=reason
	if m.RecoveryCount==0 { m.Status="RECOVERY" } else { m.Status="FAILED" }
	if s.Apps!=nil&&len(s.Apps.Mail)<64 {id:=campaignRecoveryMailID(m);exists:=false;for _,msg:=range s.Apps.Mail{if msg.ID==id{exists=true}};if !exists{body:="The scheduled review ended. One revised viewing is available. Existing observations and seals remain intact.";if reason=="scope"{body="Access was suspended after an out-of-scope attempt. One revised viewing is available under the original restrictions. No other host is authorized."};s.Apps.Mail=append(s.Apps.Mail,LocalMail{ID:id,From:"bureau@bureau.example",To:"operative@bureau.example",Subject:""+m.ID+" — revised viewing terms",Body:body,Folder:"Inbox"})}}
	if ensureMarlowe(s).Proactive { marloweEvent(s,"campaign-setback",[]string{"The operation is interrupted. Keep the records you have; review the revised terms before trying again."},true) }
	notice(s,"Campaign operation interrupted: "+reason+". Evidence retained.")
}
func campaignRecoveryMailID(m *MissionState) string { if m==nil{return ""};return campaignBriefMailID(m.ID)+"-"+m.Attempt+"-recovery" }
func campaignTick(s *State,delta int64) {
	m:=s.Mission;if m==nil||m.Status!="ACTIVE"{return};op,ok:=campaignOperation(m.ID);if !ok{return}
	m.ElapsedMS+=delta;if m.ElapsedMS>=op.BudgetMS{m.ElapsedMS=op.BudgetMS;campaignSetback(s,"deadline")}
}
func campaignProgress(s State,op campaignOperationSpec) string {
	m,c:=s.Mission,s.Investigation;observed,sealed:=0,0;if c!=nil {observed=len(c.Reads);sealed=len(c.Seals)}
	return fmt.Sprintf("%s — %s\nObserved records: %d\nSealed records: %d\nIndependent route: %s\nHeat: %d/3\nTime remaining: %d minutes\n%s",op.Title,m.Status,observed,sealed,campaignRoute(s,op),m.Heat,max64(0,op.BudgetMS-m.ElapsedMS)/60000,op.Brief)
}
func max64(a,b int64)int64{if a>b{return a};return b}
func campaignDebrief(s State,op campaignOperationSpec)string {
	m:=s.Mission;if m==nil{return "No active campaign operation."}
	if m.Status=="RECOVERY"||m.Status=="FAILED" { return "Operation interrupted: "+m.FailureReason+". Observed records and seals remain intact. Review the revised terms or archive the operation." }
	if m.Outcome!="" {
		if op.Final&&m.Outcome=="ending-arctic-walk" { return "No message. Nothing happens." }
		if op.Final { return campaignFinalDebrief(s,op) }
		return op.Title+" — "+m.Outcome+". Evidence route: "+campaignRoute(s,op)+". This closure records the choice; it does not certify unseen evidence.\n"+campaignRevealText(s,op)
	}
	return campaignProgress(s,op)
}
func campaignFinalDebrief(s State,op campaignOperationSpec) string {
	m:=s.Mission
	base:="THE ARCTIC STATION / FINAL CLOSURE\nEvidence route: "+campaignRoute(s,op)+". All three independently sourced pairs were sealed.\n"+campaignRevealText(s,op)+"\n"
	switch m.Outcome {
	case "ending-bureau": return base+"Disposition: the sealed evidence and confession are recorded for the Bureau custodian. Kessler was not sent a copy."
	case "ending-kessler": return base+"Disposition: the sealed evidence and confession were sent through Kessler's authenticated channel. The Bureau was not sent a copy."
	case "ending-arctic-walk": return "No message. Nothing happens."
	default:return base+"Disposition: no recipient was recorded."
	}
}
func campaignRevealText(s State,op campaignOperationSpec)string {
	switch op.ID {
	case "m08-tangier-shipment":if s.Campaign!=nil&&s.Campaign.Flags["marlowe-tangier-link"]!="" {return "After you confronted me with the observed metadata and equipment card, I confirmed that the PELICAN equipment token was assigned to my handler alias. The records did not establish any other role."};return "The shipment records preserve the crate, Pryce's company, and Vienna address. The image's equipment token alone is not a person's name."
	case "m16-vienna-fixer":return "Kessler says he was NIGHTINGALE's original handler. Independent transfer records support his account that Pryce sold the original intelligence; the facility and routing records identify WHITE HARBOR in the Arctic."
	case "m30-arctic-station":return op.Reveal
	default:return op.Conclusion
	}
}
func campaignOutcome(s *State,op campaignOperationSpec,choice campaignChoiceSpec) {
	if s.Campaign==nil{return}
	if op.Reveal!="" { s.Campaign.Flags[op.ID]=op.Reveal }
	switch op.ID {
	case "m08-tangier-shipment": if choice.Outcome=="marlowe-confronted"&&s.Investigation!=nil&&s.Investigation.Reads["photo-metadata"]&&s.Investigation.Reads["equipment-issue"] { s.Campaign.Flags["marlowe-tangier-link"]="The observed PELICAN records identify Marlowe as the handler alias assigned to equipment token MRL-09." }
	case "m16-vienna-fixer": s.Campaign.Flags["pryce-betrayal"]="Kessler's testimony and independent transfer records establish Pryce sold the genuine NIGHTINGALE intelligence.";s.Campaign.Flags["arctic-station"]="Independent station routing identifies WHITE HARBOR as the Arctic station.";s.Campaign.Flags["marlowe-identity"]="Kessler's first-hand testimony and the Tangier record establish Marlowe's NIGHTINGALE role.";if choice.Outcome=="vienna-met" { s.Campaign.Flags["vienna-met"]="Kessler's Vienna testimony is preserved in the campaign archive." }
	case "m30-arctic-station": s.Campaign.Flags["final-reveal"]=op.Reveal
	case "side-06": if s.Campaign.Flags["ruiz-introduced"]==""&&campaignContactMessage(s,"ruiz","Marlowe shared the bounded transit discrepancy you reviewed. I can discuss assigned records, but this introduction changes no access or authorization.","side-06") {s.Campaign.Flags["ruiz-introduced"]="introduced"}
	case "side-11": if s.Campaign.Flags["shaw-introduced"]==""&&campaignContactMessage(s,"shaw","Marlowe mentioned the archive caption case. I can help separate what the original record says from what was added later; the original still matters.","side-11") {s.Campaign.Flags["shaw-introduced"]="introduced"}
	case "m13-black-register": if s.Campaign.Flags["vance-introduced"]==""&&campaignContactMessage(s,"vance","Marlowe asked me to make myself available as an independent consultant. Behavioral interpretation stays a hypothesis; one record cannot establish motive.","m13-black-register") {s.Campaign.Flags["vance-introduced"]="introduced"}
	case "m18-glass-house": if supplementalRouteSealed(*s,op,0) {s.Campaign.Flags["vance-disclosure"]="Independent review records establish a prior authorization for Vance's failed operation, while the signatory remains sealed.";if s.Campaign.Flags["vance-introduced"]!="" {campaignContactMessage(s,"vance","The released board and archive records confirm an authorization predating deployment. The signatory is still sealed. I will not speculate about who approved it.","m18-glass-house")}}
	}
}
func campaignContactMessage(s *State,id,text,source string)bool {
	w:=ensureWorld(s);if sourceClosed(w.Contacts[id]){return false};appendContact(s,id,id,text,source);notice(s,"Secure Messenger: contact update from "+id);return true
}
func campaignAnswer(s State,q string)(string,bool) {
	if s.Campaign==nil{return "",false};w:=strings.Join(words(q)," ");flags:=s.Campaign.Flags
	switch w {
	case "who are you","who is marlowe","are you nightingale":
		if flags["marlowe-identity"]!="" { return "You found the Vienna testimony and transfer records, then compared them with the Tangier evidence. They establish that I was the NIGHTINGALE operative who uncovered Pryce's sale and refused to certify the false record.",true }
		if flags["marlowe-tangier-link"]!="" { return "The Tangier equipment card links the MRL-09 credential to my PELICAN handler alias. It does not establish whether I held another assignment.",true }
		if s.Investigation!=nil&&s.Investigation.ID=="m08-tangier-shipment"&&s.Investigation.Reads["photo-metadata"]&&s.Investigation.Reads["equipment-issue"] { return "The photograph contains equipment token MRL-09, and the independent issue card assigns that token to the PELICAN handler alias Marlowe. Those records still do not establish my other operational role. Ask me after you decide what to do with the finding.",true }
		return "I won't answer from an unseen file or a guess. If the assigned records establish something about me, we can discuss it then.",true
	case "who was nightingale","who is nightingale","what happened to nightingale":
		if flags["vienna-met"]!=""||flags["pryce-betrayal"]!="" { return "Kessler identified himself as the original handler, and the Vienna records support his account that Pryce sold the genuine intelligence. Read the archived testimony and transfer records; neither alone proves the whole story.",true }
		return "NIGHTINGALE is a codename in the records you have seen. I won't turn a label into a person's identity without supporting evidence.",true
	case "what did pryce do","where is pryce","what is the arctic station":
		if flags["final-reveal"]!="" { return flags["final-reveal"],true }
		if flags["pryce-betrayal"]!="" { return "The Vienna evidence supports a sale of the original intelligence and identifies WHITE HARBOR as a station. Pryce's confession is still unobserved.",true }
		return "We have not established that through records available to us yet.",true
	case "what happens now","who has the evidence","did you tell the bureau","where is the evidence":
		if s.Campaign.Status!="COMPLETE" { return "The station evidence is sealed. You have not recorded a recipient yet.",true }
		switch s.Campaign.Ending { case "ending-bureau":return "The sealed evidence is with the Bureau custodian. Kessler was not sent a copy.",true;case "ending-kessler":return "The sealed evidence went through Kessler's authenticated channel. The Bureau was not sent a copy.",true;case "ending-arctic-walk":return "You sent no message. The evidence remains sealed in your local archive.",true }
		return "The archive has no final disposition recorded.",true
	case "who authorized vance s operation","who authorized the operation","what happened to vance s operation":
		if flags["vance-disclosure"]!="" {return "The independent board note and archive index confirm that Vance's earlier operation was authorized before deployment, but the signatory remains sealed. Neither record names an officer, and we have no basis to assign responsibility.",true}
		if s.Investigation!=nil&&s.Investigation.ID=="m18-glass-house" {if op,ok:=campaignOperation(s.Investigation.ID);ok&&supplementalRouteSealed(s,op,0){return "The two released records confirm that an authorization existed before deployment. The signatory remains sealed; the name is not established.",true}}
		return "We have not seen a released record about that operation. I won't guess at the person responsible.",true
	}
	return "",false
}
func archiveCampaignOperation(s *State,op campaignOperationSpec) error {
	m,c:=s.Mission,s.Investigation;if m==nil||c==nil||c.ID!=op.ID||c.Attempt!=m.Attempt{return fmt.Errorf("operation investigation does not match")}
	if len(s.CaseArchive)>=MaxArchivedCases{return fmt.Errorf("case archive full")};for _,a:=range s.CaseArchive{if a.Attempt==c.Attempt{return fmt.Errorf("operation already archived")}}
	if checkChain(*s)!=nil{return fmt.Errorf("evidence chain invalid")}
	route:=campaignRoute(*s,op);if m.Status=="COMPLETED"&&route==""{return fmt.Errorf("completed operation requires a sealed independent route")}
	var b strings.Builder;fmt.Fprintf(&b,"%s / OPERATION CLOSURE\nStatus: %s\nOutcome: %s\nRoute: %s\nReason: %s\n",op.Title,m.Status,m.Outcome,route,m.FailureReason)
	if m.Status=="COMPLETED" { b.WriteString(campaignDebrief(*s,op)) } else { b.WriteString("Observed records and evidence custody are retained. The closure does not certify unseen evidence.") }
	a:=ArchivedCase{ID:c.ID,Attempt:c.Attempt,Seals:append([]Seal{},c.Seals...),Closure:&MissionClosure{Outcome:m.Outcome,Status:m.Status,Reason:m.FailureReason,Heat:m.Heat,Violations:m.Violations,Recoveries:m.RecoveryCount,ElapsedMS:m.ElapsedMS,Route:route}}
	for _,src:=range caseSources(c){if c.Reads[src.ID]{a.Artifacts=append(a.Artifacts,ArchivedArtifact{src.ID,src.Origin,src.Path,src.Text,caseDigest([]byte(src.Text))})}}
	if c.Hypothesis!=""{fmt.Fprintf(&b,"\nPlayer hypothesis (unverified): %s\n",c.Hypothesis)};for _,src:=range caseSources(c){if rel,ok:=c.Links[src.Finding];ok{fmt.Fprintf(&b,"Player link: %s %s\n",src.Finding,rel)}}
	a.Report=b.String();a.Digest=caseDigest([]byte(a.Attempt+"\n"+a.Report));a.Manifest=archiveManifest(a);s.CaseArchive=append(s.CaseArchive,a)
	for p:=range s.Files{if p==opRoot(op.ID)||strings.HasPrefix(p,opRoot(op.ID)+"/"){delete(s.Files,p)}};if strings.HasPrefix(s.CWD,opRoot(op.ID)){s.CWD=Home};redactVolumeReceipts(s)
	if s.Campaign!=nil {
		s.Campaign.Records=append(s.Campaign.Records,CampaignRecord{ID:op.ID,Attempt:m.Attempt,Outcome:m.Outcome,Route:route,Choice:m.Choice,Status:m.Status})
		if !s.Campaign.Optional&&m.Status=="COMPLETED" { s.Campaign.NextIndex++ }
		s.Campaign.CurrentID="";s.Campaign.Optional=false
		if op.Final {s.Campaign.Ending=m.Outcome;s.Campaign.Status="COMPLETE"}
	}
	s.Investigation=nil;s.Mission=nil;if s.Marlowe!=nil{s.Marlowe.Beat=nil};return nil
}
func opRoot(id string)string{return "/opt/bureau/"+id}
