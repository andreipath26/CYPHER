package engine
import("encoding/json";"strings";"testing")
func TestAuthoringContract(t *testing.T){b,_:=json.Marshal(definitions()[1]);d,e:=DecodeCaseDefinition(b);if e!=nil||d.ID!=proofID{t.Fatal(e)};for _,raw:=range []string{strings.Replace(string(b),"{","{\"ID\":\"duplicate\",",1),strings.Replace(string(b),"{","{\"unknown\":true,",1),string(b)+"{}"}{if _,e=DecodeCaseDefinition([]byte(raw));e==nil{t.Fatal("invalid case accepted")}}}
