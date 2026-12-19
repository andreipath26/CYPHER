package engine
import("fmt";"strings")
// A mission closure is not a signed complete assessment. It preserves only
// evidence actually observed, along with the player's irreversible decision.
type MissionClosure struct {
 Outcome, Status, Reason string
 Heat, Violations, Recoveries int
 ElapsedMS int64
 Trace int `json:",omitempty"`
	Route string `json:",omitempty"`
}
func closeMonacoArchive(s *State)error{
 m,c:=s.Mission,s.Investigation
 if m==nil||c==nil||c.ID!=monacoID||c.Attempt!=m.Attempt||m.Status!="COMPLETED"&&m.Status!="FAILED"{return fmt.Errorf("terminal Monaco contract required")}
 if len(s.CaseArchive)>=MaxArchivedCases{return fmt.Errorf("case archive full")}
 if err:=checkChain(*s);err!=nil{return err}
 for _,a:=range s.CaseArchive{if a.Attempt==c.Attempt{return fmt.Errorf("duplicate archived attempt")}}
 var b strings.Builder
 fmt.Fprintf(&b,"VIOLETTA / OPERATION CLOSURE\nStatus: %s\nOutcome: %s\nReason: %s\n%s\nThis is an operation record, not certification of complete evidentiary coverage.\n",m.Status,m.Outcome,m.FailureReason,missionDebrief(*s))
 a:=ArchivedCase{ID:c.ID,Attempt:c.Attempt,Seals:append([]Seal{},c.Seals...),Closure:&MissionClosure{Outcome:m.Outcome,Status:m.Status,Reason:m.FailureReason,Heat:m.Heat,Violations:m.Violations,Recoveries:m.RecoveryCount,ElapsedMS:m.ElapsedMS}}
 if m.Operations!=nil{a.Closure.Trace=m.Operations.Trace;fmt.Fprintf(&b,"Relay trace: %d/100\nContract payment: %d credits.\n",m.Operations.Trace,m.Operations.Reward)}
 for _,src:=range caseSources(c){if c.Reads[src.ID]{f:=c.Findings[src.Finding];fmt.Fprintf(&b,"%s [%s] %s\n",f.ID,f.Verdict,f.Observation);a.Artifacts=append(a.Artifacts,ArchivedArtifact{src.ID,src.Origin,src.Path,src.Text,caseDigest([]byte(src.Text))})}}
 if c.Hypothesis!=""{fmt.Fprintf(&b,"Player hypothesis (unverified): %s\n",c.Hypothesis)}
 for _,src:=range caseSources(c){if relation,ok:=c.Links[src.Finding];ok{fmt.Fprintf(&b,"Player link: %s %s\n",src.Finding,relation)}}
 for _,v:=range c.Seals{fmt.Fprintf(&b,"Seal %d: %s %s\n",v.Record.Sequence,v.Record.Finding,v.Digest)}
 a.Report=b.String();a.Digest=caseDigest([]byte(a.Attempt+"\n"+a.Report));a.Manifest=archiveManifest(a);s.CaseArchive=append(s.CaseArchive,a)
 for p:=range s.Files{if p==monacoRoot||strings.HasPrefix(p,monacoRoot+"/"){delete(s.Files,p)}}
 if s.CWD==monacoRoot||strings.HasPrefix(s.CWD,monacoRoot+"/"){s.CWD=Home}
 s.Investigation=nil;if s.Marlowe!=nil{s.Marlowe.Beat=nil};redactVolumeReceipts(s)
 return nil
}
func validateMissionClosure(a ArchivedCase,known map[string]ArchivedArtifact,sealed map[string]bool)error{
 v:=a.Closure
 if v==nil{return nil}
 if a.ID!=monacoID {
  op,ok:=campaignOperation(a.ID);if !ok||v.Trace!=0||v.ElapsedMS<0||v.ElapsedMS>op.BudgetMS||v.Heat<0||v.Heat>3||v.Violations<v.Heat||v.Violations>6||v.Recoveries<0||v.Recoveries>1{return fmt.Errorf("invalid campaign closure")}
  if v.Status=="FAILED" {if v.Outcome!=""||v.Recoveries!=1||v.Reason!="scope"&&v.Reason!="deadline"{return fmt.Errorf("invalid failed campaign closure")};return nil}
  if v.Status!="COMPLETED"||v.Reason!=""||v.Heat>=3||v.ElapsedMS>=op.BudgetMS{return fmt.Errorf("invalid completed campaign closure")}
  validOutcome:=false;for _,choice:=range op.Choices{if choice.Outcome==v.Outcome{validOutcome=true}};if !validOutcome{return fmt.Errorf("unknown campaign outcome")}
  sealedSources:=map[string]bool{};d,_:=caseDef(a.ID);for _,src:=range d.Sources{if sealed[src.Finding]{sealedSources[src.ID]=true}}
  count:=0;names:=[]string{};for i,route:=range op.Routes{ok:=true;for _,id:=range route{ok=ok&&sealedSources[id]};if ok{count++;names=append(names,fmt.Sprintf("route %d",i+1))}}
  if op.RequireAllRoutes&&count!=len(op.Routes)||count==0||v.Route!=strings.Join(names," + "){return fmt.Errorf("campaign closure route mismatch")};return nil
 }
 if v.ElapsedMS<0||v.ElapsedMS>monacoBudget||v.Heat<0||v.Heat>3||v.Violations<v.Heat||v.Violations>6||v.Recoveries<0||v.Recoveries>1||v.Trace<0||v.Trace>100||(v.Trace==100)!=(v.Reason=="trace"){return fmt.Errorf("invalid mission closure")}
 if v.Status=="FAILED"{if v.Outcome!=""||v.Recoveries!=1||!validMissionSetback(&MissionState{FailureReason:v.Reason,ElapsedMS:v.ElapsedMS,Heat:v.Heat,Operations:&OperationsState{Trace:v.Trace}}){return fmt.Errorf("invalid failed closure")};return nil}
 if v.Status!="COMPLETED"||v.Reason!=""||v.Heat>=3||v.ElapsedMS>=monacoBudget{return fmt.Errorf("invalid completed closure")}
 first:=known["document-a"].ID!="";second:=known["document-b"].ID!=""
 // Older gambled closures may have both documents but no sealed route.
 route:=sealed["M01C"]&&sealed["M01D"]||sealed["M01E"]&&sealed["M01F"]
 switch v.Outcome{
 case "handed-real":if !first||!second{return fmt.Errorf("missing completed comparison")}
 case "sent-decoy":if !first||!second{return fmt.Errorf("missing comparison")}
 case "leaked":if !first{return fmt.Errorf("missing released record")}
 case "gambled":if !first||second&&route{return fmt.Errorf("invalid gamble")}
 default:return fmt.Errorf("invalid closure outcome")
 };return nil
}
func archivedMonaco(s State)*ArchivedCase{if s.Mission==nil{return nil};for _,a:=range s.CaseArchive{if a.ID==monacoID&&a.Attempt==s.Mission.Attempt&&a.Closure!=nil{return &a}};return nil}
