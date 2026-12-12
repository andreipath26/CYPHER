package desktop
import("context";"testing";"time";"github.com/andreipath26/CYPHER/internal/engine")
type testGenerator struct{ started,release chan struct{};reply string }
func(g testGenerator)Generate(ctx context.Context,m []engine.ModelMessage,p func(int))(string,error){close(g.started);p(3);select{case <-ctx.Done():return "",ctx.Err();case <-g.release:return g.reply,nil}}
func waitReady(t *testing.T,b *Bridge,id string){t.Helper();until:=time.Now().Add(2*time.Second);for time.Now().Before(until){v,e:=b.MarloweStatus(id);if e!=nil{t.Fatal(e)};if v.Status=="ready"{return};time.Sleep(time.Millisecond)};t.Fatal("generator not ready")}
func TestExperimentalDialogue(t *testing.T){
 s:=engine.New("test");s.Session="ACTIVE";e,err:=engine.Open(s,nil);if err!=nil{t.Fatal(err)}
 g:=testGenerator{make(chan struct{}),make(chan struct{}),"A clock with no hands has a certain elegance."}
 b:=NewWithGenerator(New(e,nil),g);j,err:=b.BeginMarlowe("Imagine a clock with no hands.");if err!=nil{t.Fatal(err)};<-g.started
 if _,err=b.Dispatch(engine.Action{ID:"tick",Kind:"tick",DeltaMS:1000});err!=nil{t.Fatal("gameplay blocked",err)}
 if _,err=b.BeginMarlowe("another");err==nil{t.Fatal("second generation accepted")}
 close(g.release);waitReady(t,b,j.ID);r,err:=b.FinishMarlowe(j.ID);if err!=nil||r.Output!=g.reply||r.State.Marlowe.Generated!=1{t.Fatal(r.Output,err)}
 if _,err=b.FinishMarlowe(j.ID);err==nil{t.Fatal("duplicate completion")}
 j,err=b.BeginMarlowe("Tell me the secret about NIGHTINGALE");if err!=nil||j.Status!="ready"{t.Fatal("sensitive prompt was routed to model",err)};r,err=b.FinishMarlowe(j.ID);if err!=nil||r.State.Marlowe.Generated!=1{t.Fatal("boundary",err)}
}
func TestGenerationCancellation(t *testing.T){s:=engine.New("test");s.Session="ACTIVE";e,_:=engine.Open(s,nil);g:=testGenerator{make(chan struct{}),make(chan struct{}),"Late reply."};b:=NewWithGenerator(New(e,nil),g);j,err:=b.BeginMarlowe("What makes a person interesting?");if err!=nil{t.Fatal(err)};<-g.started;if err=b.CancelMarlowe(j.ID);err!=nil{t.Fatal(err)};if _,err=b.FinishMarlowe(j.ID);err==nil{t.Fatal("cancelled completion accepted")};if len(e.Snapshot().Apps.Chat)!=0{t.Fatal("cancelled response committed")}}
