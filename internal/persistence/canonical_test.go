package persistence
import("encoding/json";"testing";"github.com/andreipath26/CYPHER/internal/engine")
func TestCanonicalRequiredFields(t *testing.T){
 s:=engine.New("test");s.Version=1;s.System=engine.SystemState{};raw,_:=json.Marshal(s);var v map[string]json.RawMessage;_ = json.Unmarshal(raw,&v);delete(v,"System")
 v["version"]=v["Version"];delete(v,"Version");raw,_=json.Marshal(v);if _,err:=decode(raw);err==nil{t.Fatal("noncanonical field accepted")}
 v["Version"]=v["version"];delete(v,"version");delete(v,"Settings");raw,_=json.Marshal(v);if _,err:=decode(raw);err==nil{t.Fatal("missing field accepted")}
}
