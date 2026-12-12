// Command hybrid-eval exercises the actual shipped Go adapter with synthetic data.
package main
import("encoding/json";"flag";"fmt";"os";"path/filepath";"reflect";"time";"github.com/andreipath26/CYPHER/internal/desktop";"github.com/andreipath26/CYPHER/internal/engine";"github.com/andreipath26/CYPHER/internal/inference";"github.com/andreipath26/CYPHER/internal/persistence")
type Prompt struct{ID,Topic,Prompt string}
type Session struct{ID string; Prompts []string}
type Corpus struct{Version int; Prompts []Prompt; DialogueSessions []Session `json:"dialogue_sessions"`;ContinuousSessions []Session `json:"continuous_sessions"`}
type Row struct{Session,ID,Prompt,Rules,Delivered,Route string;MS float64;Reopened bool}
func check(e error){if e!=nil{panic(e)}}
func main(){
 path:=flag.String("corpus","data/eval/marlowe-v1.json","synthetic corpus");out:=flag.String("out","hybrid.json","output");runtime:=flag.String("runtime","","runtime");sha:=flag.String("runtime-sha","","runtime checksum");model:=flag.String("model","","model");shard:=flag.Int("shard",0,"shard index");shards:=flag.Int("shards",5,"shard count");flag.Parse()
 if *shards<1||*shards>10||*shard<0||*shard>=*shards{panic("invalid shard")}
 raw,e:=os.ReadFile(*path);check(e);var c Corpus;check(json.Unmarshal(raw,&c));if c.Version!=1||len(c.Prompts)<100||len(c.DialogueSessions)<20||len(c.ContinuousSessions)<5{panic("incomplete corpus")}
 srv,e:=inference.Start(*runtime,*sha,*model);check(e);defer srv.Close()
 dir,e:=os.MkdirTemp("","cypher-hybrid-eval-");check(e);defer os.RemoveAll(dir)
 rows:=[]Row{};generated:=0;fallback:=0;authored:=0;task:=0
 run:=func(id string,ps []Prompt){
  index:=task;task++;if index%*shards!=*shard{return}
  s:=engine.New("evaluation");s.Session="ACTIVE";store:=persistence.New(filepath.Join(dir,fmt.Sprintf("session-%d",index)))
  h,e:=engine.Open(s,nil);check(e);rules,e:=engine.Open(s,nil);check(e);b:=desktop.NewWithGenerator(desktop.New(h,nil),srv)
  for i,p:=range ps{
   before:=h.Snapshot();start:=time.Now();plan,e:=engine.PlanDialogue(before,fmt.Sprintf("eval-%d",i),p.Prompt);check(e)
   j,e:=b.BeginMarlowe(p.Prompt);check(e);until:=time.Now().Add(50*time.Second)
   for j.Status!="ready"{if time.Now().After(until){panic("generation timeout")};time.Sleep(20*time.Millisecond);j,e=b.MarloweStatus(j.ID);check(e)}
   result,e:=b.FinishMarlowe(j.ID);check(e);after:=h.Snapshot();if result.Output==""||after.Marlowe.Turn!=before.Marlowe.Turn+1{panic("missing delivered response")}
   if !reflect.DeepEqual(before.Files,after.Files)||!reflect.DeepEqual(before.Investigation,after.Investigation)||!reflect.DeepEqual(before.World,after.World){panic("dialogue altered authoritative state")}
   route:="authored";if after.Marlowe.Generated>before.Marlowe.Generated{if !plan.Eligible{panic("boundary reached neural route")};route="neural";generated++}else if plan.Eligible{route="fallback";fallback++}else{authored++}
   r,e:=rules.Dispatch(engine.Action{ID:fmt.Sprintf("rules-%d",i),Expected:rules.Snapshot().Revision,Kind:"marlowe.chat",Text:p.Prompt});check(e)
   row:=Row{id,p.ID,p.Prompt,r.Output,result.Output,route,float64(time.Since(start).Microseconds())/1000,false}
   if i==len(ps)/2{check(store.Save(after));restored,recovered,e:=store.Load("evaluation");check(e);if recovered||!reflect.DeepEqual(after.Apps.Chat,restored.Apps.Chat){panic("transcript reload mismatch")};h,e=engine.Open(restored,nil);check(e);b=desktop.NewWithGenerator(desktop.New(h,nil),srv);row.Reopened=true}
   rows=append(rows,row)
  }
  fmt.Printf("completed %s (%d turns)\n",id,len(ps))
 }
 for _,p:=range c.Prompts{run("single-"+p.ID,[]Prompt{p})}
 // Interleave independent 30-turn and 200-turn sessions; each shard gets
 // four short and one long session plus its share of isolated prompts.
 for _,session:=range append(c.DialogueSessions,c.ContinuousSessions...){ps:=[]Prompt{};for i,p:=range session.Prompts{ps=append(ps,Prompt{fmt.Sprintf("%d",i),"multi",p})};run(session.ID,ps)}
 v:=struct{Shard,Shards,Turns,Generated,Fallback,Authored int;Review string;Results []Row}{*shard,*shards,len(rows),generated,fallback,authored,"Synthetic actual adapter outputs; human scoring pending",rows};data,e:=json.MarshalIndent(v,"","  ");check(e);check(os.WriteFile(*out,data,0600));fmt.Printf("HYBRID_EVAL shard=%d turns=%d neural=%d fallback=%d authored=%d\n",*shard,len(rows),generated,fallback,authored)
 if generated<1{panic("no actual neural replies accepted")}
}
