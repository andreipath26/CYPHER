package cypher

import (
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "os"
 "testing"
)

func TestApprovedImage(t *testing.T) {
 b, err := os.ReadFile("docs/design/cypher_os_monaco_intelligence_workstation.png")
 if err != nil { t.Fatal(err) }
 h := sha256.Sum256(b)
 if got := hex.EncodeToString(h[:]); got != "511cb93befd9c73f634da7247714c5fb2d275cf54c53a894b493f6a1c9426890" { t.Fatalf("approved image changed: %s", got) }
}
func TestSchemaDocuments(t *testing.T) {
 for _, path := range []string{"schemas/mission.schema.json","schemas/world-state.schema.json","schemas/workstation.schema.json","schemas/investigation.schema.json"} {
  b, err := os.ReadFile(path); if err != nil { t.Fatal(err) }
  var schema map[string]any
  if err := json.Unmarshal(b, &schema); err != nil { t.Fatal(err) }
  if schema["type"] != "object" || schema["$schema"] == nil { t.Fatalf("missing schema declaration: %s",path) }
 }
}
