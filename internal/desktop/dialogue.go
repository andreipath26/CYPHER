package desktop

import("context";"crypto/rand";"encoding/hex";"fmt";"time";"github.com/andreipath26/CYPHER/internal/engine")

type Generator interface{ Generate(context.Context,[]engine.ModelMessage,func(int))(string,error) }
type DialogueStatus struct{ ID,Status string; Bytes int }
type dialogueJob struct{ plan engine.DialoguePlan; status DialogueStatus; candidate string; cancel context.CancelFunc }
func NewWithGenerator(b *Bridge,g Generator)*Bridge{b.generator=g;return b}
func(b *Bridge)DialogueMode()string{b.mu.Lock();defer b.mu.Unlock();if b.generator!=nil{return "experimental-local-model"};return "rules-only"}
func(b *Bridge)BeginMarlowe(text string)(DialogueStatus,error){
 b.mu.Lock();defer b.mu.Unlock();if b.recoveryOnly||b.job!=nil{return DialogueStatus{},fmt.Errorf("finish or cancel current dialogue first")}
 var id [16]byte;if _,e:=rand.Read(id[:]);e!=nil{return DialogueStatus{},e}
 p,e:=engine.PlanDialogue(b.e.Snapshot(),"dialogue-"+hex.EncodeToString(id[:]),text);if e!=nil{return DialogueStatus{},e}
 ctx,cancel:=context.WithTimeout(context.Background(),45*time.Second);j:=&dialogueJob{plan:p,status:DialogueStatus{ID:p.ID,Status:"ready"},cancel:cancel};b.job=j
 if !p.Eligible||b.generator==nil{cancel();return j.status,nil}
 j.status.Status="generating";g:=b.generator
 go func(){
  v,err:=g.Generate(ctx,p.Messages,func(n int){b.mu.Lock();defer b.mu.Unlock();if b.job==j&&j.status.Status=="generating"&&n>=0&&n<=2048{j.status.Bytes=n}})
  cancel();b.mu.Lock();defer b.mu.Unlock();if b.job!=j{return};if err==nil{j.candidate=v};j.status.Status="ready"
 }()
 return j.status,nil
}
func(b *Bridge)MarloweStatus(id string)(DialogueStatus,error){b.mu.Lock();defer b.mu.Unlock();if b.job==nil||b.job.status.ID!=id{return DialogueStatus{},fmt.Errorf("dialogue unavailable")};return b.job.status,nil}
func(b *Bridge)FinishMarlowe(id string)(engine.Result,error){
 b.mu.Lock();defer b.mu.Unlock();j:=b.job;if j==nil||j.status.ID!=id||j.status.Status!="ready"{return engine.Result{},fmt.Errorf("dialogue not ready")}
 b.job=nil;j.cancel();r,err:=b.e.CommitDialogue(j.plan,j.candidate);if err!=nil{return engine.Result{},err};r.State=projection(r.State);return r,nil
}
func(b *Bridge)CancelMarlowe(id string)error{b.mu.Lock();defer b.mu.Unlock();if b.job==nil||b.job.status.ID!=id{return fmt.Errorf("dialogue unavailable")};b.cancelDialogue();return nil}
func(b *Bridge)cancelDialogue(){if b.job!=nil{b.job.cancel();b.job=nil}}
