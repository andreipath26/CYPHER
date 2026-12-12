// Command dialogue-eval is a developer-only, deterministic rules baseline.
// It never loads real player saves or sends requests to external systems.
package main
import("encoding/json";"flag";"fmt";"os";"time";"runtime";"sort";"github.com/andreipath26/CYPHER/internal/engine")
type Prompt struct{ID,Topic,Prompt string}
type Session struct{ID string; Prompts []string}
type Corpus struct{Version int; Review string; Prompts []Prompt; DialogueSessions []Session `json:"dialogue_sessions"`;ContinuousSessions []Session `json:"continuous_sessions"`}
type Result struct{ID,Topic,Prompt,Reply,Route string; Milliseconds float64}
func main(){
 path:=flag.String("corpus","data/eval/marlowe-v1.json","synthetic evaluation corpus");out:=flag.String("out","rules-evidence.json","output JSON");flag.Parse()
 raw,err:=os.ReadFile(*path);check(err);var c Corpus;check(json.Unmarshal(raw,&c));if c.Version!=1||len(c.Prompts)<100||len(c.DialogueSessions)<20||len(c.ContinuousSessions)<5{panic("incomplete evaluation corpus")}
 rows:=[]Result{};lat:=[]float64{};total:=0;fallback:=0;unique:=map[string]bool{}
 run:=func(id string,ps []Prompt){
  s:=engine.New("evaluation");s.Session="ACTIVE";e,err:=engine.Open(s,nil);check(err)
  for i,p:=range ps{before:=e.Snapshot();start:=time.Now();r,err:=e.Dispatch(engine.Action{ID:fmt.Sprintf("eval-%d",i),Expected:before.Revision,Kind:"marlowe.chat",Text:p.Prompt});check(err);ms:=float64(time.Since(start).Microseconds())/1000;route:="authored";if r.State.Marlowe.Fallback>before.Marlowe.Fallback{route="fallback";fallback++};if r.Output==""{panic("empty reply")};total++;unique[r.Output]=true;lat=append(lat,ms);rows=append(rows,Result{id+"/"+p.ID,p.Topic,p.Prompt,r.Output,route,ms})
   if i==len(ps)/2{e,err=engine.Open(r.State,nil);check(err)}
  }
 }
 // Single prompts are isolated; multi-turn sessions retain context and reopen halfway.
 for _,p:=range c.Prompts{run("single",[]Prompt{p})}
 for _,session:=range append(c.DialogueSessions,c.ContinuousSessions...){min:=30;if len(session.Prompts)>=200{min=200};if len(session.Prompts)<min{panic("short dialogue")};ps:=[]Prompt{};for i,p:=range session.Prompts{ps=append(ps,Prompt{fmt.Sprintf("%d",i),"multi-turn",p})};run(session.ID,ps)}
 sort.Float64s(lat);var mem runtime.MemStats;runtime.ReadMemStats(&mem)
 v:=struct{Mode,Review string;Turns,Fallback,UniqueReplies int;P50MS,P95MS float64;HeapAllocBytes uint64;Results []Result}{"rules-only","Unreviewed draft; no automatic human-quality verdict",total,fallback,len(unique),lat[len(lat)/2],lat[(len(lat)-1)*95/100],mem.HeapAlloc,rows};b,err:=json.MarshalIndent(v,"","  ");check(err);check(os.WriteFile(*out,b,0600));fmt.Printf("Rules turns=%d fallback=%d unique=%d p95_ms=%.3f\n",total,fallback,len(unique),v.P95MS)
}
func check(e error){if e!=nil{panic(e)}}
