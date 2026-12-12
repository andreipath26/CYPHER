package desktop
import("testing";"github.com/andreipath26/CYPHER/internal/engine";"github.com/andreipath26/CYPHER/internal/persistence")
func TestRecoveryMode(t *testing.T){
 p:=persistence.NewProfiles(t.TempDir());b:=NewRecovery(p,"Profile damaged")
 if b.RecoveryStatus()==""{t.Fatal("missing warning")}
 if _,err:=b.Dispatch(engine.Action{ID:"boot",Kind:"boot"});err==nil{t.Fatal("recovery session accepted actions")}
 s,err:=b.SwitchProfile("new-profile");if err!=nil||s.Profile!="new-profile"||b.RecoveryStatus()!=""{t.Fatal(err)}
 if _,err=b.Dispatch(engine.Action{ID:"boot",Kind:"boot"});err!=nil{t.Fatal(err)}
}
