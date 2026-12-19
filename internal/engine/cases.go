package engine

import("bytes";"io";"fmt";"strings";"path";"encoding/json";"sort";"unicode/utf8")

const MaxArchivedCases = 128
const MaxArchiveBytes = 4 << 20

// Trusted, versioned authoring contract. No player-supplied definitions enter the reducer.
type CaseSource struct {
 ID, Host, Path, Text, Finding, Observation, Origin, Verdict string
 Requires []string
 Required bool
}
type CaseHost struct { ID, Name string; Allowed bool; Links []string }
type CaseProof struct { First, Second, Digest string }
type CaseDefinition struct {
 ID, Title, Root, Conclusion string
 Version int
 Hosts []CaseHost
 Sources []CaseSource
 Proof *CaseProof
}
type CaseSummary struct { ID,Title string }
type CaseCatalog struct { Cases []CaseSummary }
const proofID="training-composite"
const proofRoot="/opt/bureau/composite"
var authoredDefinitions=buildDefinitions()
func definitions()[]CaseDefinition{
	out:=append([]CaseDefinition(nil),authoredDefinitions...)
	return append(out,campaignDefinitions()...)
}
func buildDefinitions()[]CaseDefinition{
 legacy:=CaseDefinition{ID:labID,Title:"Provenance training assessment",Root:labRoot,Version:1,Conclusion:"Dispatch and receipt disagree; cause not established. Unsourced claims are not verified.",Hosts:[]CaseHost{{"dispatch.example","Dispatch archive",true,[]string{"receiving.example"}},{"receiving.example","Receiving archive",true,[]string{"dispatch.example"}},{"restricted.example","Unassigned archive",false,nil}}}
 for i,s:=range labSources{host,origin,v,required:="dispatch.example","dispatch-register","VERIFIED",true;if i==1{host="receiving.example";origin="receiving-register"};if i==2{origin="unsigned-note";v="INCONCLUSIVE";required=false};legacy.Sources=append(legacy.Sources,CaseSource{s.ID,host,s.Path,s.Text,s.Finding,s.Observation,origin,v,[]string{"dispatch","receipt"},required})}
 proof:=CaseDefinition{ID:proofID,Title:"Composite provenance training",Root:proofRoot,Version:1,Conclusion:"The independent archive fragments reproduce the authored proof. The claim that the second fragment is absent is refuted.",Hosts:[]CaseHost{{"records.example","Records archive",true,[]string{"ledger.example"}},{"ledger.example","Independent ledger",true,[]string{"records.example"}},{"sealed.example","Unassigned vault",false,nil}},Sources:[]CaseSource{
 {"fragment-a","records.example",proofRoot+"/fragment-a.txt","a","P01","Archive fragment A is present.","records-archive","VERIFIED",[]string{"fragment-b"},true},
 {"fragment-b","ledger.example",proofRoot+"/fragment-b.txt","bc","P02","Independent fragment B is present.","ledger-archive","VERIFIED",[]string{"fragment-a"},true},
 {"claim","records.example",proofRoot+"/claim.txt","Unsigned claim: fragment B is missing.","P03","Unsigned claim says fragment B is missing.","unsigned-claim","REFUTED",[]string{"fragment-b"},false},
 {"consultation","records.example",proofRoot+"/consultation.txt","Training consultation transcript. Analyst: The matching proof supports byte integrity, not the identity or motive of the author.","P04","Analyst warns that integrity is not authorship.","training-consultant","INCONCLUSIVE",[]string{"fragment-a","fragment-b"},false},
 {"recon-image","records.example",proofRoot+"/recon.png",sampleReconImage(),"P05","Synthetic image is illustrative; it does not establish a real location.","training-recon","INCONCLUSIVE",[]string{"fragment-a"},false},
 {"calibration","ledger.example",proofRoot+"/calibration.wav",sampleSignal(),"P06","Calibration pulses do not establish authorship.","training-signal","INCONCLUSIVE",[]string{"fragment-b"},false},
 },Proof:&CaseProof{"fragment-a","fragment-b",caseDigest([]byte("abc"))}}
 return []CaseDefinition{legacy,proof,monacoDefinition()}
}
func caseDef(id string)(CaseDefinition,bool){for _,d:=range definitions(){if d.ID==id{return d,true}};return CaseDefinition{},false}
func caseSource(c *Investigation,id string,byFinding bool)(CaseSource,bool){d,ok:=caseDef(c.ID);if !ok{return CaseSource{},false};for _,s:=range d.Sources{if (!byFinding&&s.ID==id)||(byFinding&&s.Finding==id){return s,true}};return CaseSource{},false}
func caseSources(c *Investigation)[]CaseSource{d,_:=caseDef(c.ID);return d.Sources}
func validateDefinition(d CaseDefinition)error{
 if !validID(d.ID)||d.Version!=1||strings.TrimSpace(d.Title)==""||len(d.Title)>128||len(d.Conclusion)>2048||!strings.HasPrefix(d.Root,"/opt/bureau/")||path.Clean(d.Root)!=d.Root||len(d.Sources)<2||len(d.Sources)>32||len(d.Hosts)==0||len(d.Hosts)>16{return fmt.Errorf("invalid case header")}
 hosts:=map[string]CaseHost{};for _,h:=range d.Hosts{if !validID(h.ID)||!strings.HasSuffix(h.ID,".example")||h.Name==""||hosts[h.ID].ID!=""{return fmt.Errorf("invalid host")};hosts[h.ID]=h}
 for _,h:=range d.Hosts{seen:=map[string]bool{};for _,v:=range h.Links{if v==h.ID||hosts[v].ID==""||seen[v]{return fmt.Errorf("invalid host edge")};seen[v]=true}}
 sources:=map[string]CaseSource{};findings:=map[string]bool{};paths:=map[string]bool{};required:=0
 for _,s:=range d.Sources{if !validID(s.ID)||!validID(s.Finding)||!validID(s.Origin)||sources[s.ID].ID!=""||findings[s.Finding]||paths[s.Path]||path.Dir(s.Path)!=d.Root||path.Clean(s.Path)!=s.Path||!hosts[s.Host].Allowed||s.Text==""||len(s.Text)>MaxFile||!utf8.ValidString(s.Text)||s.Observation==""||len(s.Observation)>1024{return fmt.Errorf("invalid source")}
 switch s.Verdict{case "VERIFIED","REFUTED","INCONCLUSIVE":default:return fmt.Errorf("invalid verdict")};if s.Required{if s.Verdict!="VERIFIED"{return fmt.Errorf("required source not verifiable")};required++}
 sources[s.ID]=s;findings[s.Finding]=true;paths[s.Path]=true}
 if required<2&&!isCampaignOperation(d.ID){return fmt.Errorf("insufficient required sources")};origins:=map[string]bool{};for _,s:=range d.Sources{if s.Required{origins[s.Origin]=true}};if required>0&&len(origins)<2{return fmt.Errorf("required sources not independent")}
 if op,ok:=operationForCase(d.ID);ok{if len(op.Routes)<2||len(op.Choices)<1{return fmt.Errorf("campaign operation requires routes and choices")};seen:=map[string]bool{};routes:=append(append([][]string{},op.Routes...),op.SupplementalRoutes...);for _,route:=range routes{if len(route)!=2{return fmt.Errorf("campaign route must have two independent sources")};for _,id:=range route{src,exists:=sources[id];if !exists||seen[id]{return fmt.Errorf("campaign route has unknown or repeated source")};seen[id]=true;if len(src.Requires)==0{return fmt.Errorf("campaign route lacks corroboration")}}};for _,src:=range d.Sources{if !seen[src.ID]&&!op.Optional{return fmt.Errorf("campaign source is outside a route")}}}
 for _,s:=range d.Sources{independent:=false;seen:=map[string]bool{};for _,id:=range s.Requires{x,ok:=sources[id];if !ok||seen[id]{return fmt.Errorf("unknown or repeated prerequisite")};seen[id]=true;if x.Origin!=s.Origin&&x.ID!=s.ID{independent=true}};if !independent{return fmt.Errorf("no independent corroboration for %s",s.ID)}}
 if d.Proof!=nil{a,b:=sources[d.Proof.First],sources[d.Proof.Second];if a.ID==""||b.ID==""||a.ID==b.ID||!a.Required||!b.Required||a.Origin==b.Origin||d.Proof.Digest!=caseDigest([]byte(a.Text+b.Text)){return fmt.Errorf("invalid composite proof")}}
 return nil
}
func seedCase(s *State,d CaseDefinition){s.Files[d.Root]=Node{Directory:true,Owner:"root",Mode:0755};for _,a:=range d.Sources{s.Files[a.Path]=Node{Owner:"root",Mode:0444,Text:a.Text}}}
func casePathAllowed(s State,p string)bool{
 for _,d:=range definitions(){if p==d.Root||strings.HasPrefix(p,d.Root+"/"){return s.Investigation!=nil&&s.Investigation.ID==d.ID}}
 return true
}
type PublicSource struct{ ID,Host,Path string; Read bool; Origin string }
type CaseNetwork struct{ Title,Root string; Hosts []CaseHost; Sources []PublicSource; ProofRequired bool; ProofAccepted bool }
func publicNetwork(state State)CaseNetwork{
 c:=state.Investigation;d,_:=caseDef(c.ID);n:=CaseNetwork{Title:d.Title,Root:d.Root,Hosts:d.Hosts,ProofRequired:d.Proof!=nil,ProofAccepted:c.Proof!=""};o:=operations(state);if c.ID!=monacoID{o=nil}
 if o!=nil {n.Hosts=[]CaseHost{};for _,h:=range d.Hosts{if o.Discovered[h.ID]||!h.Allowed{if !o.Scanned[h.ID]{h.Links=nil};n.Hosts=append(n.Hosts,h)}}}
 for _,s:=range d.Sources{if o!=nil&&!o.Discovered[s.Host]{continue};p:=PublicSource{ID:s.ID,Host:s.Host,Path:s.Path,Read:c.Reads[s.ID]};if p.Read{p.Origin=s.Origin};n.Sources=append(n.Sources,p)};return n
}
func caseJSON(v any)string{b,_:=json.Marshal(v);return string(b)}
func proofAction(s *State,a Action)(string,error){
 c:=s.Investigation;d,_:=caseDef(c.ID);if d.Proof==nil{return "",fmt.Errorf("no composite proof required")}
 first,_:=caseSource(c,d.Proof.First,false);second,_:=caseSource(c,d.Proof.Second,false)
 if !c.Reads[first.ID]||!c.Reads[second.ID]||!checkArtifact(*s,first)||!checkArtifact(*s,second){return "",fmt.Errorf("read both independent source artifacts first")}
 switch a.Kind{case "whaxon.proof.create":
  p,e:=Resolve(s.CWD,a.Path);if e!=nil{return "",e};q,e:=Resolve(s.CWD,a.Target);if e!=nil{return "",e};if p!=first.Path||q!=second.Path{return "",fmt.Errorf("proof requires the authored source pair in order")}
  return caseDigest([]byte(first.Text+second.Text)),nil
 case "whaxon.proof.verify":if a.Text!=d.Proof.Digest{return "",fmt.Errorf("composite digest mismatch")};if c.Proof==a.Text{return "Proof already accepted.",nil};c.Proof=a.Text;c.Pending="";addAudit(c,"proof","composite");handlerProgress(s);return "Composite proof accepted.",nil}
 return "",fmt.Errorf("unknown proof action")
}
type ArchivedCase struct{ ID,Attempt,Report,Digest string; Closure *MissionClosure `json:",omitempty"`; Artifacts []ArchivedArtifact `json:",omitempty"`; Seals []Seal `json:",omitempty"`; Manifest string `json:",omitempty"` }
type ArchivedArtifact struct{ ID,Origin,Path,Text,SHA256 string }
func archiveCase(s *State)error{
 c:=s.Investigation;if c==nil||c.Submitted==""{return fmt.Errorf("submit current case before opening another")}
 if len(s.CaseArchive)>=MaxArchivedCases{return fmt.Errorf("case archive full")}
 text:=report(*s);if c.Submitted!=caseDigest([]byte(c.Attempt+"\n"+text)){return fmt.Errorf("invalid archived report")}
 for _,a:=range s.CaseArchive{if a.Attempt==c.Attempt{return fmt.Errorf("duplicate archived attempt")}};a:=ArchivedCase{ID:c.ID,Attempt:c.Attempt,Report:text,Digest:c.Submitted,Seals:append([]Seal{},c.Seals...)};for _,v:=range caseSources(c){if c.Reads[v.ID]{a.Artifacts=append(a.Artifacts,ArchivedArtifact{v.ID,v.Origin,v.Path,v.Text,caseDigest([]byte(v.Text))})}};a.Manifest=archiveManifest(a);s.CaseArchive=append(s.CaseArchive,a)
 d,_:=caseDef(c.ID);for k:=range s.Files{if k==d.Root||strings.HasPrefix(k,d.Root+"/"){delete(s.Files,k)}};if s.CWD==d.Root||strings.HasPrefix(s.CWD,d.Root+"/"){s.CWD=Home}
 redactVolumeReceipts(s);return nil
}
func archiveManifest(a ArchivedCase)string{a.Manifest="";b,_:=json.Marshal(a);return caseDigest(b)}
func validateArchive(s State)error{
 total:=0;for _,v:=range s.CaseArchive{total+=len(v.Report);for _,a:=range v.Artifacts{total+=len(a.Text)}};if total>MaxArchiveBytes{return fmt.Errorf("archive byte limit")};if len(s.CaseArchive)>MaxArchivedCases{return fmt.Errorf("archive limit")}
 seen:=map[string]bool{}
 for _,a:=range s.CaseArchive{
  d,ok:=caseDef(a.ID);if !ok||!validID(a.Attempt)||seen[a.Attempt]||len(a.Report)>MaxFile||a.Digest!=caseDigest([]byte(a.Attempt+"\n"+a.Report)){return fmt.Errorf("invalid case archive")};seen[a.Attempt]=true
  // Older development saves retained only the report. Never fabricate missing artifacts.
  if a.Manifest==""&&len(a.Artifacts)==0&&len(a.Seals)==0&&a.Closure==nil{if a.ID==monacoID{return fmt.Errorf("Monaco archive requires closure")};continue}
  if a.Manifest!=archiveManifest(a)||len(a.Artifacts)>len(d.Sources)||len(a.Seals)>len(d.Sources){return fmt.Errorf("invalid archive manifest")}
  known:=map[string]ArchivedArtifact{};for _,v:=range a.Artifacts{var expected CaseSource;for _,x:=range d.Sources{if x.ID==v.ID{expected=x;break}};if expected.ID==""||known[v.ID].ID!=""||v.Origin!=expected.Origin||v.Path!=expected.Path||v.Text!=expected.Text||v.SHA256!=caseDigest([]byte(v.Text)){return fmt.Errorf("invalid archived artifact")};known[v.ID]=v}
  prev:=strings.Repeat("0",64);sealed:=map[string]bool{};for i,v:=range a.Seals{r:=v.Record;var spec CaseSource;for _,x:=range d.Sources{if x.Finding==r.Finding{spec=x;break}};if spec.ID==""||spec.Verdict!="VERIFIED"||sealed[r.Finding]||known[spec.ID].ID==""||r.Artifact!=spec.ID||r.ArtifactSHA256!=known[spec.ID].SHA256||r.Verdict!="VERIFIED"||r.Attempt!=a.Attempt||r.Sequence!=i+1||r.Previous!=prev||recordDigest(r)!=v.Digest{return fmt.Errorf("invalid archived evidence chain")};for _,id:=range spec.Requires{if known[id].ID==""{return fmt.Errorf("missing archived corroboration")}};sealed[r.Finding]=true;prev=v.Digest}
  if a.Closure!=nil{if e:=validateMissionClosure(a,known,sealed);e!=nil{return e}}else{if a.ID==monacoID{return fmt.Errorf("Monaco archive requires closure")};for _,x:=range d.Sources{if x.Required&&!sealed[x.Finding]{return fmt.Errorf("archived coverage incomplete")}}}
 }
 return nil
}
type ArchiveSummary struct{ID,Attempt,Digest string;Artifacts []PublicSource;Closure *MissionClosure}
func archiveSummaries(s State)[]ArchiveSummary{out:=[]ArchiveSummary{};for _,a:=range s.CaseArchive{v:=ArchiveSummary{ID:a.ID,Attempt:a.Attempt,Digest:a.Digest,Closure:a.Closure};for _,r:=range a.Artifacts{v.Artifacts=append(v.Artifacts,PublicSource{ID:r.ID,Path:r.Path,Read:true,Origin:r.Origin})};out=append(out,v)};return out}
func archivedSource(s State,attempt,id string)(ArchivedArtifact,error){for _,a:=range s.CaseArchive{if a.Attempt==attempt{for _,v:=range a.Artifacts{if v.ID==id{return v,nil}}}};return ArchivedArtifact{},fmt.Errorf("unknown archived source")}
func archivedProof(s State,a Action)(string,error){
 // Source selectors use ATTEMPT/ARTIFACT; this is not a host or virtual path.
 split:=func(v string)(ArchivedArtifact,error){p:=strings.Split(v,"/");if len(p)!=2||!validID(p[0])||!validID(p[1]){return ArchivedArtifact{},fmt.Errorf("expected attempt/artifact")};return archivedSource(s,p[0],p[1])}
 first,e:=split(a.Path);if e!=nil{return "",e};second,e:=split(a.Target);if e!=nil{return "",e};if first.Origin==second.Origin||first.SHA256==""||second.SHA256==""{return "",fmt.Errorf("independent archived sources required")}
 return caseDigest([]byte(first.Text+second.Text)),nil
}
type ReportScore struct{ Accuracy,Completeness,Provenance,Objectivity,Confidentiality,Reasoning int; Feedback []string }
func rubric(s State)ReportScore{
 c:=s.Investigation;r:=ReportScore{Confidentiality:100,Feedback:[]string{"Confidentiality: report uses scoped fictional records; free-text hypotheses are not checked for factual truth."}};d,_:=caseDef(c.ID);total,correct,required,sealed:=0,0,0,0
 for _,v:=range d.Sources{if f,ok:=c.Findings[v.Finding];ok{total++;if f.Verdict==v.Verdict{correct++}};if v.Required{required++;for _,seal:=range c.Seals{if seal.Record.Finding==v.Finding{sealed++;break}}}}
 if total>0{r.Accuracy=correct*100/total};if required>0{r.Completeness=sealed*100/required};if checkChain(s)==nil&&required>0{r.Provenance=sealed*100/required};if total>0{r.Objectivity=correct*100/total}
 if c.Hypothesis!=""{r.Reasoning=25;for _,rel:=range c.Links{if rel=="supports"||rel=="contradicts"{r.Reasoning+=25}};if r.Reasoning>100{r.Reasoning=100}}
 if d.Proof!=nil&&c.Proof==""{r.Completeness=r.Completeness/2;r.Feedback=append(r.Feedback,"Composite proof missing.")}
 if !coverage(s){r.Feedback=append(r.Feedback,"Resolve observed findings and seal required evidence.")};if r.Reasoning<100{r.Feedback=append(r.Feedback,"Optional: state a hypothesis and link supporting or contradictory evidence. This measures structure, not truth.")}
 return r
}
func caseTimeline(c *Investigation)string{var b strings.Builder;for _,a:=range c.Audit{fmt.Fprintf(&b,"%03d %s %s\n",a.Sequence,a.Action,a.Target)};return b.String()}
func caseIndex(state State,q string)string{q=strings.ToLower(q);var out []PublicSource;for _,a:=range publicNetwork(state).Sources{if strings.Contains(strings.ToLower(a.Path+" "+a.Host+" "+a.Origin),q){out=append(out,a)}};sort.Slice(out,func(i,j int)bool{return out[i].Path<out[j].Path});return caseJSON(out)}

func hostSources(state State,host string)[]PublicSource{out:=[]PublicSource{};for _,s:=range publicNetwork(state).Sources{if s.Host==host{out=append(out,s)}};return out}

// DecodeCaseDefinition is an authoring-time contract, not an import endpoint.
// All nested objects reject duplicate or case-variant keys and unknown fields.
func DecodeCaseDefinition(raw []byte)(CaseDefinition,error){
 var d CaseDefinition
 if len(raw)==0||len(raw)>2<<20{return d,fmt.Errorf("case definition size")}
 decoder:=json.NewDecoder(bytes.NewReader(raw));decoder.UseNumber()
 var visit func(int)error
 visit=func(depth int)error{
  if depth>16{return fmt.Errorf("case nesting limit")};t,e:=decoder.Token();if e!=nil{return e}
  switch t{case json.Delim('{'):seen:=map[string]bool{};for decoder.More(){k,e:=decoder.Token();if e!=nil{return e};name,ok:=k.(string);if !ok{return fmt.Errorf("invalid key")};name=strings.ToLower(name);if seen[name]{return fmt.Errorf("duplicate field")};seen[name]=true;if e=visit(depth+1);e!=nil{return e}};_,e=decoder.Token();return e
  case json.Delim('['):for decoder.More(){if e=visit(depth+1);e!=nil{return e}};_,e=decoder.Token();return e}
  return nil
 }
 if e:=visit(0);e!=nil{return d,e};if _,e:=decoder.Token();e!=io.EOF{return d,fmt.Errorf("trailing data")}
 decoder=json.NewDecoder(bytes.NewReader(raw));decoder.DisallowUnknownFields();if e:=decoder.Decode(&d);e!=nil{return d,e}
 return d,validateDefinition(d)
}
