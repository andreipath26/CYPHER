package engine

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// Existing canonical outcome tests traverse the real relay path instead of
// injecting unlocked artifacts or bypassing the reducer.
func readMonacoTestRecord(s State, run func(Action) Result, suffix string) Result {
	var src CaseSource
	for _, v := range caseSources(s.Investigation) {
		if v.Path == monacoRoot+suffix {
			src = v
			break
		}
	}
	if src.ID == "" {
		panic("unknown fixture " + suffix)
	}
	if o := operations(s); o != nil && !o.Acquired[src.ID] {
		if !o.Discovered[src.Host] {
			run(Action{Kind: "operation.scan", Target: "auction.example"})
		}
		method := "quiet"
		if src.ID == "seating" || src.ID == "correspondence" {
			method = "interview"
		} else if !o.Scanned[src.Host] {
			run(Action{Kind: "operation.scan", Target: src.Host})
		}
		run(Action{Kind: "operation.acquire", Target: src.ID, Text: method})
	}
	return run(Action{Kind: "file.read", Path: src.Path})
}

func relayHarness(t *testing.T) (*Engine, func(Action) Result, func(Action)) {
	t.Helper()
	s := New("relay-test")
	s.Session = "ACTIVE"
	e, err := Open(s, nil)
	if err != nil {
		t.Fatal(err)
	}
	i := 0
	dispatch := func(a Action) (Result, error) {
		i++
		a.ID = fmt.Sprintf("relay-%d", i)
		a.Expected = e.Snapshot().Revision
		return e.Dispatch(a)
	}
	run := func(a Action) Result {
		t.Helper()
		r, err := dispatch(a)
		if err != nil {
			t.Fatalf("%s %s: %v", a.Kind, a.Target, err)
		}
		return r
	}
	reject := func(a Action) {
		t.Helper()
		rev := e.Snapshot().Revision
		if _, err := dispatch(a); err == nil {
			t.Fatalf("unexpected success: %s %s", a.Kind, a.Target)
		}
		if e.Snapshot().Revision != rev {
			t.Fatal("rejected action changed revision")
		}
	}
	run(Action{Kind: "mission.offer"})
	run(Action{Kind: "mail.read", Target: "m01-brief"})
	run(Action{Kind: "mission.accept", Enabled: true})
	return e, run, reject
}

func TestRelayDiscoveryAccessAndHumanRoute(t *testing.T) {
	e, run, reject := relayHarness(t)
	p := monacoRoot + "/lot17-a.txt"
	for _, a := range []Action{{Kind: "file.read", Path: p}, {Kind: "file.hash", Path: p}, {Kind: "file.copy", Path: p, Target: Home + "/Documents/copied.txt"}, {Kind: "operation.scan", Target: "archive.example"}, {Kind: "operation.acquire", Target: "document-a", Text: "quiet"}} {
		reject(a)
	}
	if out := run(Action{Kind: "file.list", Path: monacoRoot}).Output; out != "" {
		t.Fatal(out)
	}
	var n CaseNetwork
	if err := json.Unmarshal([]byte(run(Action{Kind: "whaxon.network"}).Output), &n); err != nil {
		t.Fatal(err)
	}
	for _, h := range n.Hosts {
		if h.ID == "registry.example" || h.ID == "archive.example" {
			t.Fatal("undiscovered host exposed")
		}
	}
	if out := run(Action{Kind: "whaxon.host", Target: "auction.example"}).Output; strings.Contains(out, "archive.example") || strings.Contains(out, "registry.example") {
		t.Fatal("host directory disclosed undiscovered links", out)
	}
	reject(Action{Kind: "whaxon.host", Target: "archive.example"})
	reject(Action{Kind: "mission.connect", Target: "registry.example"})
	if out := run(Action{Kind: "operation.status"}).Output; strings.Contains(out, "archive.example") || strings.Contains(out, "registry.example") || strings.Contains(out, "NIGHTINGALE") {
		t.Fatal("relay status leaked undiscovered content", out)
	}
	rScan := run(Action{Kind: "terminal.exec", Text: "net scan auction.example"})
	if !strings.Contains(rScan.Output, "access-log") || !strings.Contains(rScan.Output, "archive.example") {
		t.Fatal("unhelpful scanned directory", rScan.Output)
	}
	if out := run(Action{Kind: "whaxon.host", Target: "auction.example"}).Output; !strings.Contains(out, "archive.example") {
		t.Fatal("host directory missing scanned links", out)
	}
	if out := run(Action{Kind: "mission.connect", Target: "archive.example"}).Output; !strings.Contains(out, "not yet scanned") {
		t.Fatal("incorrect connection feedback", out)
	}
	reject(Action{Kind: "operation.acquire", Target: "correspondence", Text: "interview"})
	run(Action{Kind: "operation.acquire", Target: "seating", Text: "interview"})
	reject(Action{Kind: "operation.acquire", Target: "correspondence", Text: "interview"})
	run(Action{Kind: "file.read", Path: monacoRoot + "/seating.txt"})
	run(Action{Kind: "operation.acquire", Target: "correspondence", Text: "interview"})
	run(Action{Kind: "file.read", Path: monacoRoot + "/correspondence.txt"})
	for _, id := range []string{"M01C", "M01D"} {
		run(Action{Kind: "whaxon.validate", Target: id})
		run(Action{Kind: "whaxon.seal", Target: id})
	}
	for _, suffix := range []string{"/lot17-a.txt", "/lot17-b.txt"} {
		readMonacoTestRecord(e.Snapshot(), run, suffix)
	}
	if e.Snapshot().Mission.Operations.Trace != 20 || missionRoute(e.Snapshot()) != "social" {
		t.Fatal(e.Snapshot().Mission.Operations)
	}
	r := run(Action{Kind: "mission.preview", Target: "send-a"})
	r = run(Action{Kind: "mission.confirm", Text: r.State.Mission.Pending, Enabled: true})
	if r.State.World.Balance != 1600 || r.State.Mission.Operations.Reward != 600 {
		t.Fatal("missing canonical reward")
	}
	run(Action{Kind: "mission.archive", Enabled: true})
	if _, err := Open(e.Snapshot(), nil); err != nil {
		t.Fatal("save reopen", err)
	}
}

func TestRelayTraceAndRecovery(t *testing.T) {
	e, run, reject := relayHarness(t)
	run(Action{Kind: "operation.scan", Target: "auction.example"})
	run(Action{Kind: "operation.scan", Target: "archive.example"})
	for _, id := range []string{"document-a", "document-b"} {
		run(Action{Kind: "operation.acquire", Target: id, Text: "burst"})
	}
	r := run(Action{Kind: "operation.acquire", Target: "access-log", Text: "burst"})
	if r.State.Mission.Status != "RECOVERY" || r.State.Mission.FailureReason != "trace" || r.State.Mission.Operations.Acquired["access-log"] {
		t.Fatal(r.State.Mission)
	}
	reject(Action{Kind: "file.read", Path: monacoRoot + "/access-log.txt"})
	run(Action{Kind: "mission.recover", Enabled: true})
	if e.Snapshot().Mission.Operations.Trace != 0 || !e.Snapshot().Mission.Operations.Acquired["document-a"] {
		t.Fatal("recovery lost retrieved evidence")
	}
	run(Action{Kind: "operation.acquire", Target: "access-log", Text: "quiet"})
	run(Action{Kind: "operation.scan", Target: "registry.example"})
	run(Action{Kind: "operation.acquire", Target: "time-register", Text: "quiet"})
	before := e.Snapshot().Mission.ElapsedMS
	run(Action{Kind: "operation.cooldown"})
	if e.Snapshot().Mission.Operations.Trace != 0 || e.Snapshot().Mission.ElapsedMS-before != 240000 {
		t.Fatal("missing cooldown tradeoff")
	}
	for _, p := range []string{"lot17-a.txt", "lot17-b.txt", "access-log.txt", "time-register.txt"} {
		run(Action{Kind: "file.read", Path: monacoRoot + "/" + p})
	}
	for _, id := range []string{"M01E", "M01F"} {
		run(Action{Kind: "whaxon.validate", Target: id})
		run(Action{Kind: "whaxon.seal", Target: id})
	}
	if route := missionRoute(e.Snapshot()); route != "forensic" {
		t.Fatal(route)
	}
	r = run(Action{Kind: "mission.preview", Target: "send-a"})
	run(Action{Kind: "mission.confirm", Text: r.State.Mission.Pending, Enabled: true})
}

func TestRelayDeadlineInterruptsWithoutGrantingRecord(t *testing.T) {
	e, run, _ := relayHarness(t)
	run(Action{Kind: "operation.scan", Target: "auction.example"})
	run(Action{Kind: "operation.scan", Target: "archive.example"})
	for e.Snapshot().Mission.ElapsedMS < monacoBudget-60000 {
		run(Action{Kind: "tick", DeltaMS: 60000})
	}
	r := run(Action{Kind: "operation.acquire", Target: "document-a", Text: "quiet"})
	if !strings.Contains(r.Output, "interrupted") || r.State.Mission.Status != "RECOVERY" || r.State.Mission.Operations.Acquired["document-a"] {
		t.Fatal(r.Output)
	}
}

func TestRelayLegacyAcceptedSave(t *testing.T) {
	e, _, _ := relayHarness(t)
	s := e.Snapshot()
	s.Mission.Operations = nil
	legacy, err := Open(s, nil)
	if err != nil {
		t.Fatal(err)
	}
	r, err := legacy.Dispatch(Action{Kind: "file.read", Path: monacoRoot + "/lot17-a.txt", ID: "legacy-read", Expected: s.Revision})
	if err != nil || !r.State.Investigation.Reads["document-a"] {
		t.Fatal(err)
	}
}
