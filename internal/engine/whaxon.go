package engine

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "fmt"
 "strings"
)

// Initial authored fictional training case; not a campaign mission.
const labRoot = "/opt/bureau/training"
const labID = "training-provenance"
type sourceSpec struct { ID, Path, Text, Finding, Observation string }
var labSources = []sourceSpec{
 {"dispatch",labRoot+"/dispatch.txt","Dispatch register\nReference: EX-17\nDeclared destination: Archive A\n","F01","Dispatch EX-17 declares Archive A."},
 {"receipt",labRoot+"/receipt.txt","Independent receiving register\nReference: EX-17\nReceived at: Archive B\n","F02","Receiving register records EX-17 at Archive B."},
 {"rumor",labRoot+"/note.txt","Unsigned note\nSomeone says EX-17 was destroyed. No source or date.\n","F03","Unsigned note alleges destruction; provenance absent."},
}
type Finding struct { ID, Artifact, Observation, Verdict string }
type SealRecord struct {
 Artifact, ArtifactSHA256, Finding, Verdict, Attempt string
 Sequence int
 Previous string
}
type Seal struct { Record SealRecord; Digest string }
type CaseAudit struct { Sequence int; Action, Target string }
type Investigation struct {
 ID, Attempt string
 Reads map[string]bool
 Findings map[string]Finding
 Seals []Seal
 Audit []CaseAudit
 Hypothesis string
 Links map[string]string
 Pending, Submitted string
 Proof string `json:",omitempty"`
 Markers []MediaMarker `json:",omitempty"`
}
func caseDigest(b []byte)string{h:=sha256.Sum256(b);return hex.EncodeToString(h[:])}
func recordDigest(r SealRecord)string{b,_:=json.Marshal(r);return caseDigest(b)}
func sourceByID(id string)(sourceSpec,bool){for _,d:=range labSources{if d.ID==id{return d,true}};return sourceSpec{},false}
func sourceByFinding(id string)(sourceSpec,bool){for _,d:=range labSources{if d.Finding==id{return d,true}};return sourceSpec{},false}
func addAudit(c *Investigation,kind,target string){c.Audit=append(c.Audit,CaseAudit{len(c.Audit)+1,kind,target})}
func seedLab(s *State){
 s.Files[labRoot]=Node{Directory:true,Owner:"root",Mode:0755}
 for _,d:=range labSources{s.Files[d.Path]=Node{Owner:"root",Mode:0444,Text:d.Text}}
}
func observe(s *State,p string,n Node){
	c:=s.Investigation;if c==nil||c.Submitted!=""{return};if s.Mission!=nil&&s.Mission.ID==c.ID&&s.Mission.Status!="ACTIVE"{return}
 for _,d:=range caseSources(c){if d.Path!=p||n.Text!=d.Text||c.Reads[d.ID]{continue};c.Reads[d.ID]=true;c.Findings[d.Finding]=Finding{d.Finding,d.ID,d.Observation,"UNVALIDATED"};c.Pending="";addAudit(c,"read",d.ID);handlerProgress(s)}
}
func verdict(c *Investigation,id string)string{
 if c==nil{return ""};d,ok:=caseSource(c,id,true);if !ok||!c.Reads[d.ID]{return ""}
 for _,v:=range d.Requires{if !c.Reads[v]{return ""}};return d.Verdict
}
func checkArtifact(s State,d CaseSource)bool{n,ok:=s.Files[d.Path];return ok&&casePathAllowed(s,d.Path)&&traverse(s,d.Path)==nil&&!n.Directory&&n.Text==d.Text&&n.Owner=="root"&&n.Mode==0444}
func checkChain(s State)error{
 c:=s.Investigation;if c==nil{return fmt.Errorf("no active investigation")}
 prev:=strings.Repeat("0",64);seen:=map[string]bool{}
 for i,seal:=range c.Seals{r:=seal.Record;d,ok:=caseSource(c,r.Finding,true);f,exists:=c.Findings[r.Finding]
  if !ok||!exists||seen[r.Finding]||f.Verdict!="VERIFIED"||verdict(c,r.Finding)!="VERIFIED"||r.Artifact!=d.ID||r.ArtifactSHA256!=caseDigest([]byte(d.Text))||!checkArtifact(s,d)||r.Verdict!="VERIFIED"||r.Attempt!=c.Attempt||r.Sequence!=i+1||r.Previous!=prev||seal.Digest!=recordDigest(r){return fmt.Errorf("evidence chain invalid at sequence %d",i+1)}
  seen[r.Finding]=true;prev=seal.Digest
 };return nil
}
func coverage(s State)bool{
 c:=s.Investigation;if c==nil||checkChain(s)!=nil{return false}
	if op,ok:=operationForCase(c.ID);ok{return campaignCoverage(s,op)}
 d,_:=caseDef(c.ID)
 for _,src:=range d.Sources{if src.Required{found:=false;for _,r:=range c.Seals{if r.Record.Finding==src.Finding{found=true}};if !found{return false}};if f,ok:=c.Findings[src.Finding];ok&&f.Verdict!=src.Verdict{return false}}
 return d.Proof==nil||c.Proof==d.Proof.Digest
}
func report(s State)string{
 c:=s.Investigation;var b strings.Builder
 d,_:=caseDef(c.ID);if c.ID==labID{b.WriteString("WHAXON / TRAINING PROVENANCE\nScope: "+labRoot+"\n")}else{b.WriteString("WHAXON / "+d.Title+"\nScope: "+d.Root+"\n")}
 for _,d:=range caseSources(c){if f,ok:=c.Findings[d.Finding];ok{fmt.Fprintf(&b,"%s [%s] %s\n",f.ID,f.Verdict,f.Observation);if c.ID!=labID{fmt.Fprintf(&b,"  Source: %s (%s) %s\n",d.ID,d.Origin,d.Path)}}else{fmt.Fprintf(&b,"%s: not observed\n",d.Finding)}}
 for _,r:=range c.Seals{fmt.Fprintf(&b,"Seal %d: %s %s\n",r.Record.Sequence,r.Record.Finding,r.Digest)}
 if c.Hypothesis!=""{b.WriteString("Player hypothesis (unverified): "+c.Hypothesis+"\n")}
 for _,d:=range caseSources(c){if relation,ok:=c.Links[d.Finding];ok{fmt.Fprintf(&b,"Player link: %s %s\n",d.Finding,relation)}}
 for _,m:=range c.Markers{fmt.Fprintf(&b,"Player media annotation: %s @ %d ms — %s\n",m.Source,m.TimeMS,m.Note)};if c.Proof!=""{b.WriteString("Composite proof: "+c.Proof+"\n")};if coverage(s){b.WriteString("Coverage: COMPLETE. "+d.Conclusion+"\n")}else if c.ID==labID{b.WriteString("Coverage: INCOMPLETE. Verify and seal both independent registers; resolve any observed uncertain finding.\n")}else{b.WriteString("Coverage: INCOMPLETE. Resolve observed findings, seal required records and complete proof.\n")}
 return b.String()
}
func reportToken(s State)string{return caseDigest([]byte(s.Investigation.Attempt+"\n"+report(s)))}
func validateInvestigation(s State)error{
 c:=s.Investigation;if c==nil{return nil}
 d,ok:=caseDef(c.ID);if !ok||validateDefinition(d)!=nil||!validID(c.Attempt)||c.Reads==nil||c.Findings==nil||c.Links==nil||len(c.Reads)>len(d.Sources)||len(c.Findings)>len(d.Sources)||len(c.Seals)>len(d.Sources)||len(c.Audit)>256||len(c.Hypothesis)>2048||len(c.Links)>len(d.Sources){return fmt.Errorf("invalid investigation")}
 if c.Proof!=""&&(d.Proof==nil||c.Proof!=d.Proof.Digest||!c.Reads[d.Proof.First]||!c.Reads[d.Proof.Second]){return fmt.Errorf("invalid proof")};for _,d:=range caseSources(c){if !checkArtifact(s,d){return fmt.Errorf("authored artifact changed")}}
 for id,v:=range c.Reads{d,ok:=caseSource(c,id,false);if !ok||!v||c.Findings[d.Finding].ID!=d.Finding{return fmt.Errorf("invalid source read")}}
 for id,f:=range c.Findings{d,ok:=caseSource(c,id,true);if !ok||!c.Reads[d.ID]||f.ID!=id||f.Artifact!=d.ID||f.Observation!=d.Observation||(f.Verdict!="UNVALIDATED"&&f.Verdict!=verdict(c,id)){return fmt.Errorf("invalid finding")}}
 for id,r:=range c.Links{if _,ok:=c.Findings[id];!ok||(r!="supports"&&r!="contradicts"&&r!="context"){return fmt.Errorf("invalid hypothesis link")}}
 for i,a:=range c.Audit{if a.Sequence!=i+1||len(a.Action)>64||len(a.Target)>128{return fmt.Errorf("invalid audit")}}
 if e:=validateMarkers(c);e!=nil{return e};if e:=checkChain(s);e!=nil{return e}
 if c.Pending!=""&&(!coverage(s)||c.Pending!=reportToken(s)||c.Submitted!=""){return fmt.Errorf("invalid pending report")}
 if c.Submitted!=""&&(!coverage(s)||c.Submitted!=reportToken(s)){return fmt.Errorf("invalid submitted report")}
 return nil
}
func investigate(s *State,a Action)(string,error){
 if a.Kind=="whaxon.catalog"{catalog:=[]CaseSummary{{labID,"Provenance training assessment"},{proofID,"Composite provenance training"},{monacoID,"The Midnight Auction — Monaco"}};for _,op:=range campaignOperations(){catalog=append(catalog,CaseSummary{op.ID,op.Title+" — "+op.Location})};return caseJSON(catalog),nil}
 if a.Kind=="whaxon.archive"{return caseJSON(archiveSummaries(*s)),nil}
 if a.Kind=="whaxon.archive.artifact"{v,e:=archivedSource(*s,a.Path,a.Target);if e!=nil{return "",e};return v.Text,nil}
 if a.Kind=="whaxon.archive.proof"{return archivedProof(*s,a)}
 if a.Kind=="whaxon.archive.read"{for _,v:=range s.CaseArchive{if v.Attempt==a.Target{return v.Report,nil}};return "",fmt.Errorf("unknown archive entry")}
 if a.Kind=="whaxon.export"{if !a.Enabled||s.Investigation==nil||s.Investigation.Submitted==""{return "",fmt.Errorf("submitted report and explicit export confirmation required")};p,e:=Resolve(s.CWD,a.Path);if e!=nil||!strings.HasPrefix(p,Home+"/Evidence/"){return "",fmt.Errorf("export to virtual Evidence directory")};return apply(s,Action{Kind:"file.create",ID:a.ID,Path:p,Text:report(*s)})}
 if a.Kind=="whaxon.start"{
  id:=a.Target;if id==""{id=labID};d,ok:=caseDef(id);if !ok||validateDefinition(d)!=nil{return "",fmt.Errorf("unknown or invalid authored case")};if id==monacoID&&(s.Mission==nil||s.Mission.Status!="ACTIVE"||s.Mission.Attempt!=a.ID){return "",fmt.Errorf("accept the formal Monaco contract first")};if op,ok:=campaignOperation(id);ok{if s.Mission==nil||s.Mission.ID!=id||s.Mission.Status!="ACTIVE"||s.Mission.Attempt!=a.ID||s.Campaign==nil||s.Campaign.CurrentID!=id||s.Campaign.Optional!=op.Optional{return "",fmt.Errorf("accept the formal campaign contract first")}};if s.Investigation!=nil{if s.Investigation.ID==monacoID||isCampaignOperation(s.Investigation.ID){return "",fmt.Errorf("archive the current campaign operation first")};if err:=archiveCase(s);err!=nil{return "",err}}
  seedCase(s,d);s.Investigation=&Investigation{ID:id,Attempt:a.ID,Reads:map[string]bool{},Findings:map[string]Finding{},Links:map[string]string{},Seals:[]Seal{},Audit:[]CaseAudit{}}
  addAudit(s.Investigation,"start",id);handlerProgress(s);if id==monacoID{return "VIOLETTA opened. Read the authorized records in "+d.Root+".",nil};if op,ok:=campaignOperation(id);ok{return op.Title+" opened. Read the assigned fictional records in "+d.Root+".",nil};return "Training case opened. Read the records in "+d.Root+".",nil
 }
 c:=s.Investigation;if c==nil{return "",fmt.Errorf("open the training investigation first")}
 switch a.Kind{
 case "whaxon.media.list","whaxon.media.open":return mediaAction(s,a)
 case "whaxon.host":if s.Mission!=nil&&s.Mission.ID==c.ID&&s.Mission.Status=="ACTIVE"{d,_:=caseDef(c.ID);allowed:=false;for _,h:=range d.Hosts{if h.ID==a.Target&&h.Allowed{allowed=true}};if !allowed{return missionConnect(s,a.Target)}};d,_:=caseDef(c.ID);for _,h:=range d.Hosts{if h.ID==a.Target&&h.Allowed{if o:=operations(*s);o!=nil&&c.ID==monacoID{if !o.Discovered[h.ID]{return "",fmt.Errorf("host not discovered; scan its linked relay first")};if !o.Scanned[h.ID]{h.Links=nil}};return caseJSON(struct{Host CaseHost; Sources []PublicSource}{h,hostSources(*s,h.ID)}),nil}};return "",fmt.Errorf("host outside authorized fictional scope")
 case "whaxon.scope":d,_:=caseDef(c.ID);label:="TRAINING ONLY";if c.ID==monacoID{label="VIOLETTA / AUTHORIZED CONTRACT"}else if op,ok:=campaignOperation(c.ID);ok{label=op.Title+" / AUTHORIZED FICTIONAL CONTRACT"};return label+"\nAuthorized fictional records: "+d.Root+"\nNo network access or real targets.",nil
 case "whaxon.network":return caseJSON(publicNetwork(*s)),nil
 case "whaxon.index":return caseIndex(*s,a.Text),nil
 case "whaxon.timeline":return caseTimeline(c),nil
 case "whaxon.debrief":if c.ID==monacoID{return monacoProgressText(*s),nil};if op,ok:=campaignOperation(c.ID);ok{return campaignProgress(*s,op),nil};return coverageDebrief(*s),nil
 case "whaxon.rubric":return caseJSON(rubric(*s)),nil
 case "whaxon.findings":var b strings.Builder;for _,d:=range caseSources(c){if f,ok:=c.Findings[d.Finding];ok{fmt.Fprintf(&b,"%s [%s] %s\n",f.ID,f.Verdict,f.Observation)}};return b.String(),nil
 case "whaxon.evidence":if e:=checkChain(*s);e!=nil{return "",e};b,_:=json.MarshalIndent(c.Seals,"","  ");return string(b),nil
 case "whaxon.audit":b,_:=json.MarshalIndent(c.Audit,"","  ");return string(b),nil
 case "whaxon.report.preview":
  if c.ID==monacoID{return monacoAssessment(*s),nil}
  if c.Submitted==""{c.Pending="";if coverage(*s){c.Pending=reportToken(*s)}}
  if !coverage(*s){return "Coverage: INCOMPLETE.\n"+coverageDebrief(*s),nil};return report(*s),nil
 }
 if c.Submitted!=""{return "",fmt.Errorf("report already submitted; case is read-only")};if c.ID==monacoID&&s.Mission!=nil&&s.Mission.Status!="ACTIVE"{return "",fmt.Errorf("contract not active; existing investigation retained read-only")}
 // Reserve capacity for observations and mandatory completion. Optional edits are bounded.
 if len(c.Audit)>=128&&(a.Kind=="whaxon.hypothesis"||a.Kind=="whaxon.link"){return "",fmt.Errorf("optional edit limit reached")}
 switch a.Kind{
 case "whaxon.media.mark":if len(c.Audit)>=128{return "",fmt.Errorf("optional edit limit reached")};return mediaAction(s,a)
 case "whaxon.proof.create","whaxon.proof.verify":return proofAction(s,a)
 case "whaxon.validate":
  f,ok:=c.Findings[a.Target];if !ok{return "",fmt.Errorf("finding not observed")};v:=verdict(c,a.Target);if v==""{return "",fmt.Errorf("independent supporting records not yet read")};if f.Verdict==v{return v,nil};f.Verdict=v;c.Findings[a.Target]=f;c.Pending="";addAudit(c,"validate",a.Target);handlerProgress(s);if v=="REFUTED"||v=="INCONCLUSIVE"{worldProgress(s,"contradiction")};return v,nil
 case "whaxon.seal":
  f,ok:=c.Findings[a.Target];if !ok||f.Verdict!="VERIFIED"{return "",fmt.Errorf("only verified findings may be sealed")}
  if e:=checkChain(*s);e!=nil{return "",e};for _,seal:=range c.Seals{if seal.Record.Finding==f.ID{return seal.Digest,nil}}
  d,_:=caseSource(c,f.ID,true);if !checkArtifact(*s,d){return "",fmt.Errorf("source integrity failure")};prev:=strings.Repeat("0",64);if len(c.Seals)>0{prev=c.Seals[len(c.Seals)-1].Digest}
  r:=SealRecord{d.ID,caseDigest([]byte(d.Text)),f.ID,f.Verdict,c.Attempt,len(c.Seals)+1,prev};h:=recordDigest(r);c.Seals=append(c.Seals,Seal{r,h});c.Pending="";addAudit(c,"seal",f.ID);handlerProgress(s);worldProgress(s,"seal");return h,nil
 case "whaxon.hypothesis":
  if len(a.Text)>2048{return "",fmt.Errorf("hypothesis too long")};c.Hypothesis=a.Text;c.Pending="";addAudit(c,"hypothesis","");return "",nil
 case "whaxon.link":
  if _,ok:=c.Findings[a.Target];!ok{return "",fmt.Errorf("finding not observed")};switch a.Text{case "supports","contradicts","context":c.Links[a.Target]=a.Text;case "remove":delete(c.Links,a.Target);default:return "",fmt.Errorf("invalid relation")};c.Pending="";addAudit(c,"link",a.Target);return "",nil
 case "whaxon.report.submit":
  if c.ID==monacoID||isCampaignOperation(c.ID){return "",fmt.Errorf("use the operation decision controls; campaign closures are separate from report certification")}
  if !a.Enabled||c.Pending==""||a.Text!=c.Pending||!coverage(*s)||c.Pending!=reportToken(*s){return "",fmt.Errorf("complete report preview and explicit matching confirmation required")};c.Submitted=c.Pending;c.Pending="";addAudit(c,"submit",c.ID);handlerProgress(s);worldProgress(s,"submit");notice(s,"Training report accepted.");return "Training report submitted. Case archived.",nil
 default:return "",fmt.Errorf("unknown WHAXON action")
 }
}
