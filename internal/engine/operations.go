package engine

import (
	"fmt"
	"math"
	"strings"
)

// OperationsState is the persistent, deterministic fictional access ledger.
// It is local to the Monaco attempt; no host sockets, shell or real services
// are used. Nil is retained for compatibility with older accepted contracts.
type OperationsState struct {
	Discovered map[string]bool
	Scanned    map[string]bool
	Acquired   map[string]bool
	Trace      int
	Log        []string
	Reward     int
}

func newOperations() *OperationsState {
	return &OperationsState{
		Discovered: map[string]bool{"auction.example": true},
		Scanned:    map[string]bool{}, Acquired: map[string]bool{},
		Log: []string{"Secure relay active. Auction records are your initial network entry."},
	}
}

func operations(s State) *OperationsState {
	if s.Mission == nil || s.Mission.ID != monacoID {
		return nil
	}
	return s.Mission.Operations
}

func operationLog(o *OperationsState, message string) {
	o.Log = append(o.Log, message)
	if len(o.Log) > 32 {
		o.Log = o.Log[len(o.Log)-32:]
	}
}

func operationHost(id string) (CaseHost, bool) {
	d := monacoDefinition()
	for _, h := range d.Hosts {
		if h.ID == id && h.Allowed {
			return h, true
		}
	}
	return CaseHost{}, false
}

func operationPathAllowed(s State, p string) bool {
	if !strings.HasPrefix(p, monacoRoot+"/") {
		return true
	}
	o := operations(s)
	if o == nil {
		return true
	}
	d := monacoDefinition()
	for _, src := range d.Sources {
		if p == src.Path {
			return o.Acquired[src.ID]
		}
	}
	return true
}

// Advancing the operation clock also advances the fictional workstation clock.
// On expiry the action is interrupted, never silently granted after a deadline.
func operationSpend(s *State, duration int64) (bool, error) {
	m := s.Mission
	if duration > monacoBudget-m.ElapsedMS {
		duration = monacoBudget - m.ElapsedMS
	}
	if duration < 0 || s.TimeMS > math.MaxInt64-duration {
		return false, fmt.Errorf("operation clock exhausted")
	}
	advanceTime(s, duration)
	return m.Status == "ACTIVE", nil
}

func operationAction(s *State, a Action) (string, error) {
	o := operations(*s)
	if o == nil {
		return "", fmt.Errorf("fictional relay is available for newly accepted Monaco contracts")
	}
	if a.Kind == "operation.status" {
		return caseJSON(o), nil
	}
	if s.Mission.Status != "ACTIVE" {
		return "", fmt.Errorf("the viewing is not active; relay records retained")
	}
	switch a.Kind {
	case "operation.scan":
		host, allowed := operationHost(a.Target)
		if !allowed {
			return missionConnect(s, a.Target)
		}
		if !o.Discovered[a.Target] {
			return "", fmt.Errorf("host not discovered; inspect a linked host first")
		}
		if o.Scanned[a.Target] {
			return "Service directory already cached.", nil
		}
		ok, err := operationSpend(s, 30000)
		if err != nil {
			return "", err
		}
		if !ok {
			return "Scan interrupted by the viewing deadline.", nil
		}
		o.Trace += 2
		if o.Trace >= 100 {
			o.Trace = 100
			operationLog(o, "Relay traced; service directory unavailable.")
			missionSetback(s, "trace")
			return "Relay traced. Await the recovery instruction.", nil
		}
		o.Scanned[host.ID] = true
		for _, id := range host.Links {
			if _, allowed := operationHost(id); allowed {
				o.Discovered[id] = true
			}
		}
		message := fmt.Sprintf("Service directory cached: %s. Assigned links discovered.", host.ID)
		operationLog(o, message)
		// Show only the host's fictional service methods and record identifiers.
		// Contents remain local-file gated after retrieval.
		var directory strings.Builder
		directory.WriteString(message)
		directory.WriteString("\nRecord service:")
		for _, src := range monacoDefinition().Sources {
			if src.Host != host.ID {
				continue
			}
			method := "quiet (2m, +8 trace) or burst (30s, +35 trace)"
			if src.ID == "seating" || src.ID == "correspondence" {
				method = "interview (3m, no trace)"
			}
			fmt.Fprintf(&directory, "\n  %s — %s", src.ID, method)
		}
		if len(host.Links) > 0 {
			fmt.Fprintf(&directory, "\nDiscovered links: %s", strings.Join(host.Links, ", "))
		}
		fmt.Fprintf(&directory, "\nRelay trace: %d/100.", o.Trace)
		return directory.String(), nil
	case "operation.acquire":
		src, ok := caseSource(s.Investigation, a.Target, false)
		if !ok {
			return "", fmt.Errorf("unknown assigned record")
		}
		if o.Acquired[src.ID] {
			return "Record already in your local case files: " + src.Path, nil
		}
		if !o.Discovered[src.Host] {
			return "", fmt.Errorf("discover the host through the auction relay first")
		}
		interview := src.ID == "seating" || src.ID == "correspondence"
		duration, trace := int64(0), 0
		if interview {
			if a.Text != "interview" {
				return "", fmt.Errorf("this record is released by its human custodian; request an interview")
			}
			if src.ID == "correspondence" && !s.Investigation.Reads["seating"] {
				return "", fmt.Errorf("the courier needs an invitation reference; read the seating register first")
			}
			duration = 180000
		} else {
			if !o.Scanned[src.Host] {
				return "", fmt.Errorf("scan the assigned host for its record service first")
			}
			switch a.Text {
			case "quiet":
				duration, trace = 120000, 8
			case "burst":
				duration, trace = 30000, 35
			default:
				return "", fmt.Errorf("choose quiet or burst transfer")
			}
		}
		ok, err := operationSpend(s, duration)
		if err != nil {
			return "", err
		}
		if !ok {
			return "Retrieval interrupted by the viewing deadline; existing records retained.", nil
		}
		o.Trace += trace
		if o.Trace >= 100 {
			o.Trace = 100
			operationLog(o, "Relay traced; transfer interrupted before completion.")
			missionSetback(s, "trace")
			return "Relay traced. Transfer interrupted; existing records retained.", nil
		}
		o.Acquired[src.ID] = true
		message := fmt.Sprintf("Record retrieved via %s: %s", a.Text, src.Path)
		if interview {
			if src.ID == "seating" {
				message = "The event steward released the seating register. Read the invitation references in " + src.Path
			} else {
				message = "The courier recognized your invitation reference and released independent correspondence: " + src.Path
			}
		}
		operationLog(o, message)
		return fmt.Sprintf("%s\nRelay trace: %d/100; viewing time used: %d seconds.", message, o.Trace, duration/1000), nil
	case "operation.cooldown":
		if o.Trace == 0 {
			return "", fmt.Errorf("relay has no trace to clear")
		}
		ok, err := operationSpend(s, 240000)
		if err != nil {
			return "", err
		}
		if !ok {
			return "Cooldown interrupted by the viewing deadline.", nil
		}
		o.Trace -= 50
		if o.Trace < 0 {
			o.Trace = 0
		}
		operationLog(o, "Relay rotated after four minutes; trace reduced by up to 50 points.")
		return fmt.Sprintf("Relay rotated. Trace %d/100.", o.Trace), nil
	}
	return "", fmt.Errorf("unknown fictional operation")
}

func validateOperations(s State) error {
	o := operations(s)
	if o == nil {
		return nil
	}
	m := s.Mission
	if m.Status == "OFFERED" || o.Discovered == nil || !o.Discovered["auction.example"] || o.Scanned == nil || o.Acquired == nil ||
		o.Trace < 0 || o.Trace > 100 || len(o.Log) == 0 || len(o.Log) > 32 || o.Reward < 0 || o.Reward > 600 {
		return fmt.Errorf("invalid fictional relay state")
	}
	if (o.Trace == 100) != (m.FailureReason == "trace") {
		return fmt.Errorf("invalid trace setback")
	}
	if m.Status != "COMPLETED" && o.Reward != 0 {
		return fmt.Errorf("premature contract reward")
	}
	if m.Status == "COMPLETED" {
		if o.Reward != expectedOperationReward(s) {
			return fmt.Errorf("contract reward disagrees with outcome and evidence")
		}
		if o.Reward != 0 {
			found := false
			if s.World != nil {
				for _, entry := range s.World.Ledger {
					if entry.ID == operationPaymentID(m.Attempt) && entry.Amount == o.Reward && entry.Reason == "VIOLETTA contract payment" {
						found = true
						break
					}
				}
			}
			if !found {
				return fmt.Errorf("contract payment missing from ledger")
			}
		}
	}
	for id, yes := range o.Discovered {
		if _, ok := operationHost(id); !ok || !yes || id != "auction.example" && !o.Scanned["auction.example"] {
			return fmt.Errorf("invalid discovered host")
		}
	}
	if o.Scanned["auction.example"] && (!o.Discovered["registry.example"] || !o.Discovered["archive.example"]) {
		return fmt.Errorf("scanned auction relay missing its linked hosts")
	}
	for id, yes := range o.Scanned {
		if !yes || !o.Discovered[id] {
			return fmt.Errorf("invalid scanned host")
		}
	}
	d := monacoDefinition()
	for id, yes := range o.Acquired {
		var source CaseSource
		for _, src := range d.Sources {
			if src.ID == id {
				source = src
				break
			}
		}
		if source.ID == "" || !yes || !o.Discovered[source.Host] {
			return fmt.Errorf("invalid acquired record")
		}
		if id != "seating" && id != "correspondence" && !o.Scanned[source.Host] {
			return fmt.Errorf("record acquired without service discovery")
		}
	}
	if o.Acquired["correspondence"] && !o.Acquired["seating"] {
		return fmt.Errorf("missing invitation reference")
	}
	if c := s.Investigation; c != nil && c.ID == monacoID {
		for id := range c.Reads {
			if !o.Acquired[id] {
				return fmt.Errorf("observed record not acquired")
			}
		}
		if o.Acquired["correspondence"] && !c.Reads["seating"] {
			return fmt.Errorf("invitation reference not observed")
		}
	}
	for _, entry := range o.Log {
		if len(entry) == 0 || len(entry) > 256 {
			return fmt.Errorf("invalid operation log")
		}
	}
	return nil
}

// Pay the earned reward once, in the same reducer transaction as the choice.
// Canonical decisions remain playable even with incomplete provenance.
func operationReward(s *State) error {
	o := operations(*s)
	if o == nil {
		return nil
	}
	amount := expectedOperationReward(*s)
	if amount > 0 {
		id := operationPaymentID(s.Mission.Attempt)
		if err := ledger(s, id, "VIOLETTA contract payment", amount); err != nil {
			return err
		}
	}
	o.Reward = amount
	operationLog(o, fmt.Sprintf("Contract closed. Payment: %d credits.", amount))
	return nil
}

func operationPaymentID(attempt string) string {
	return "contract-" + caseDigest([]byte(attempt))[:32]
}

func expectedOperationReward(s State) int {
	switch s.Mission.Outcome {
	case "handed-real":
		complete := missionRoute(s) != ""
		if a := archivedMonaco(s); a != nil {
			sealed := map[string]bool{}
			for _, seal := range a.Seals {
				sealed[seal.Record.Finding] = true
			}
			complete = sealed["M01C"] && sealed["M01D"] || sealed["M01E"] && sealed["M01F"]
		}
		if complete {
			return 600
		}
		return 300
	case "gambled":
		return 150
	case "sent-decoy":
		return 100
	}
	return 0
}
