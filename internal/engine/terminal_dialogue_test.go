package engine
import "testing"
func TestTerminalDialogueText(t *testing.T){q,e:=TerminalDialogueText("marlowe \"Tell me a joke\"");if e!=nil||q!="Tell me a joke"{t.Fatal(q,e)};for _,line:=range []string{"marlowe memory","marlowe history 1","marlowe confront","ls"}{q,e=TerminalDialogueText(line);if e!=nil||q!=""{t.Fatal(line,q,e)}};if _,e=TerminalDialogueText("marlowe | ls");e==nil{t.Fatal("shell operator accepted")}}
