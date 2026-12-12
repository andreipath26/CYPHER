package engine
import("fmt";"strings")
// Debrief names only already observed findings; unseen requirements are counted,
// not identified. It is separate from signed report bytes for save compatibility.
func coverageDebrief(s State)string{
 c:=s.Investigation;if c==nil{return "No active assessment."}
 var b strings.Builder
 if coverage(s){return "Coverage complete. Review the report before confirming submission."}
 missing:=0;sealed:=map[string]bool{};for _,v:=range c.Seals{sealed[v.Record.Finding]=true}
 d,_:=caseDef(c.ID)
 for _,src:=range d.Sources{
  f,ok:=c.Findings[src.Finding];if !ok{if src.Required{missing++};continue}
  if f.Verdict=="UNVALIDATED"{n:=0;for _,id:=range src.Requires{if !c.Reads[id]{n++}};if n>0{fmt.Fprintf(&b,"%s: independent corroboration incomplete (%d supporting records still unread). Continue scoped investigation.\n",f.ID,n)}else{fmt.Fprintf(&b,"%s: observation ready for validation.\n",f.ID)}}else if src.Required&&!sealed[f.ID]{fmt.Fprintf(&b,"%s: verified but not sealed. Preserve the observed record.\n",f.ID)}
 }
 if missing>0{fmt.Fprintf(&b,"%d required observations remain undiscovered. Review authorized records; their identities are not disclosed here.\n",missing)}
 if d.Proof!=nil&&c.Proof==""{b.WriteString("Required composite proof is incomplete. Establish the independent source pair before verification.\n")}
 if checkChain(s)!=nil{b.WriteString("Evidence integrity check failed. Do not submit; inspect the chain.\n")}
 b.WriteString("Existing observations are preserved. No submission or irreversible action has occurred.")
 return b.String()
}
