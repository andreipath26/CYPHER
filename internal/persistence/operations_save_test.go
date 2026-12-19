package persistence

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/andreipath26/CYPHER/internal/engine"
)

// Exercise the actual on-disk checksummed profile, not only an Engine clone.
func TestMonacoOperationsSaveResumeAndPayment(t *testing.T) {
	profiles := NewProfiles(t.TempDir())
	e, _, err := profiles.Open("relay-save")
	if err != nil {
		t.Fatal(err)
	}
	seq := 0
	run := func(a engine.Action) engine.Result {
		t.Helper()
		seq++
		a.ID = fmt.Sprintf("relay-save-%d", seq)
		a.Expected = e.Snapshot().Revision
		r, err := e.Dispatch(a)
		if err != nil {
			t.Fatalf("%s %s: %v", a.Kind, a.Target, err)
		}
		return r
	}
	run(engine.Action{Kind: "boot"})
	run(engine.Action{Kind: "login"})
	run(engine.Action{Kind: "mission.offer"})
	run(engine.Action{Kind: "mail.read", Target: "m01-brief"})
	run(engine.Action{Kind: "mission.accept", Enabled: true})
	run(engine.Action{Kind: "operation.scan", Target: "auction.example"})
	run(engine.Action{Kind: "operation.scan", Target: "archive.example"})
	run(engine.Action{Kind: "operation.acquire", Target: "document-a", Text: "quiet"})
	run(engine.Action{Kind: "file.read", Path: "/opt/bureau/monaco/lot17-a.txt"})
	before := e.Snapshot()
	run(engine.Action{Kind: "restart"})
	e, _, err = profiles.Open("relay-save")
	if err != nil {
		t.Fatal(err)
	}
	run(engine.Action{Kind: "login"})
	after := e.Snapshot()
	if !reflect.DeepEqual(before.Mission.Operations, after.Mission.Operations) || !after.Investigation.Reads["document-a"] {
		t.Fatal("operation topology, acquired records, trace or reads were lost after restart")
	}
	run(engine.Action{Kind: "operation.acquire", Target: "document-b", Text: "quiet"})
	run(engine.Action{Kind: "file.read", Path: "/opt/bureau/monaco/lot17-b.txt"})
	balance := e.Snapshot().World.Balance
	p := run(engine.Action{Kind: "mission.preview", Target: "send-a"})
	r := run(engine.Action{Kind: "mission.confirm", Enabled: true, Text: p.State.Mission.Pending})
	if r.State.Mission.Operations.Reward != 300 || r.State.World.Balance != balance+300 {
		t.Fatalf("comparison-only payment mismatch: %#v", r.State.Mission.Operations)
	}
	e, _, err = profiles.Open("relay-save")
	if err != nil {
		t.Fatal(err)
	}
	got := e.Snapshot()
	if got.World.Balance != balance+300 || got.Mission.Operations.Reward != 300 || got.Mission.Outcome != "handed-real" {
		t.Fatal("payment or outcome not persisted")
	}
}

// Existing accepted profiles have no Operations field; their progress must not
// become inaccessible after upgrade, and strict v2 decoding must accept them.
func TestMonacoLegacyAcceptedSave(t *testing.T) {
	e, err := engine.Open(engine.New("legacy-monaco"), nil)
	if err != nil {
		t.Fatal(err)
	}
	for i, a := range []engine.Action{
		{Kind: "boot"}, {Kind: "login"}, {Kind: "mission.offer"}, {Kind: "mail.read", Target: "m01-brief"}, {Kind: "mission.accept", Enabled: true},
	} {
		a.ID = fmt.Sprintf("legacy-step-%d", i)
		a.Expected = e.Snapshot().Revision
		if _, err := e.Dispatch(a); err != nil {
			t.Fatal(err)
		}
	}
	s := e.Snapshot()
	s.Mission.Operations = nil // equivalent to an accepted pre-redesign v2 save
	st := New(t.TempDir())
	if err := st.Save(s); err != nil {
		t.Fatal(err)
	}
	got, recovered, err := st.Load("legacy-monaco")
	if err != nil || recovered || got.Mission.Operations != nil {
		t.Fatalf("legacy save rejected: %v", err)
	}
	legacy, err := engine.Open(got, st.Save)
	if err != nil {
		t.Fatal(err)
	}
	_, err = legacy.Dispatch(engine.Action{ID: "legacy-read", Expected: got.Revision, Kind: "file.read", Path: "/opt/bureau/monaco/lot17-a.txt"})
	if err != nil {
		t.Fatalf("legacy record inaccessible: %v", err)
	}
}
