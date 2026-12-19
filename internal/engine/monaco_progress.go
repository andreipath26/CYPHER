package engine
import("fmt";"strings")
// Supplemental correspondence is diegetic orientation, not a substitute
// for independently observed and sealed investigation records.
func monacoOrientation(s *State){
 if s.Apps==nil||len(s.Apps.Mail)>=63{return}
 for _,m:=range s.Apps.Mail{if m.ID=="m01-orientation"{return}}
 s.Apps.Mail=append(s.Apps.Mail,LocalMail{ID:"m01-orientation",From:"bureau@bureau.example",To:"operative@bureau.example",Subject:"VIOLETTA — viewing arrangements",Folder:"Inbox",Body:"The auction organizer has released two versions of the lot's documentation. Your access covers the auction records, independent registry and assigned archive only.\n\nThe organizer's invitations and courier correspondence are separate records. The registry also maintains a chronology of archive transfers. Neither a catalog label nor a single timestamp establishes provenance.\n\nOpen WHAXON Network and scan the auction relay to discover the archive and registry. Retrieve technical records with quiet or burst transfers; trace accumulates on the relay. The steward and courier release administrative records by interview. Use the document viewer or terminal to read retrieved records, then Findings to validate and seal supporting observations. The analysis tool can compare document versions. Keep your conclusions separate from what the records actually establish.\n\nThe viewing clock runs only during an active workstation session. If the agreed window closes, await the recovery instruction. No activity outside the assigned scope is authorized."})
 notice(s,"Secure Mail: viewing arrangements")
}
// Progress is a truthful projection of observed facts. Never include unseen
// findings, filenames or identities in a hint or report.
type MonacoProgress struct {
 Compared bool
 Observed,Verified,Sealed int
 IndependentRoute string
 Status string
 Heat int
 RemainingMS int64
 CanRecover bool
 Trace int
 Reward int
}
func monacoProgress(s State)MonacoProgress{
 m,c:=s.Mission,s.Investigation;p:=MonacoProgress{}
 if m==nil{return p};p.Status=m.Status;p.Heat=m.Heat;p.RemainingMS=monacoBudget-m.ElapsedMS;p.CanRecover=m.Status=="RECOVERY"&&m.RecoveryCount==0
 if o:=operations(s);o!=nil{p.Trace=o.Trace;p.Reward=o.Reward};if c==nil||c.ID!=monacoID{return p}
 p.Compared=c.Reads["document-a"]&&c.Reads["document-b"];p.Observed=len(c.Reads);p.Sealed=len(c.Seals);p.IndependentRoute=missionRoute(s)
 for _,f:=range c.Findings{if f.Verdict=="VERIFIED"{p.Verified++}}
 return p
}
func monacoHint(s State,tier int)string{
 p:=monacoProgress(s);c:=s.Investigation
 if p.Status!="ACTIVE"{return "The viewing is not active. Review Secure Mail and the contract debrief."}
 if tier<1{tier=1};if tier>4{tier=4}
 if o:=operations(s);o!=nil{if !o.Scanned["auction.example"]{return "Scan the auction relay in WHAXON Network (or net scan auction.example) to discover linked hosts."};if !o.Acquired["document-a"]||!o.Acquired["document-b"]{return "Scan the assigned archive service and retrieve both lot versions. Quiet transfers trade time for low trace; burst transfers are faster but draw attention."}}
 if !p.Compared{return []string{"Don't assume a catalog label is correct. Examine the assigned records.","Look at the authorized archive and compare its available document versions.","Read both versions and identify where their authorizations disagree.","In WHAXON Network select the assigned archive, read its documents, then use Document Analysis to compare them."}[tier-1]}
 if p.IndependentRoute!=""{return "You have independently supported provenance. Review the observed versions and the recipient before confirming your decision."}
 // Give guidance for an already chosen route, without naming unseen artifacts.
 if c.Reads["seating"]||c.Reads["correspondence"]||c.Reads["access-log"]||c.Reads["time-register"]{
  return []string{"One source isn't enough. Establish its independent corroboration.","Return to the assigned records and find a separate account of the same event.","Validate the supporting observations once both independent accounts have been read.","Use Findings to validate and seal a corroborated pair of provenance records. You need one independently sufficient route, not every record."}[tier-1]
 }
 return []string{"The versions disagree. Find an independent account of their provenance.","Either administrative correspondence or archive chronology can support your investigation.","Follow a pair of independent records from the auction and registry; compare their account of the transfer.","Read supporting records from two independent origins, then validate and seal the corroborated pair in Findings."}[tier-1]
}
func monacoProgressText(s State)string{
 p:=monacoProgress(s)
 return fmt.Sprintf("VIOLETTA — %s\nObserved records: %d\nVerified observations: %d\nSealed records: %d\nDocument comparison: %t\nIndependent provenance: %s\nHeat: %d/3\nRelay trace: %d/100\nContract payment: %d credits\nViewing time remaining: %d minutes\n%s",p.Status,p.Observed,p.Verified,p.Sealed,p.Compared,strings.TrimSpace(p.IndependentRoute),p.Heat,p.Trace,p.Reward,p.RemainingMS/60000,monacoHint(s,1))
}
