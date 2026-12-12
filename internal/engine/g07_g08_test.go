package engine

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

type g07g08Harness struct {
	t   *testing.T
	e   *Engine
	seq int
}

func (h *g07g08Harness) Fatalf(format string, args ...any) {
	h.t.Helper()
	h.t.Fatalf(format, args...)
}

func newG07G08Harness(t *testing.T) *g07g08Harness {
	t.Helper()
	s := New("g07-g08-test")
	s.Session = "ACTIVE"
	e, err := Open(s, nil)
	if err != nil {
		t.Fatal(err)
	}
	return &g07g08Harness{t: t, e: e}
}

func (h *g07g08Harness) run(a Action) Result {
	h.t.Helper()
	h.seq++
	a.ID = fmt.Sprintf("g07-g08-%d", h.seq)
	a.Expected = h.e.Snapshot().Revision
	r, err := h.e.Dispatch(a)
	if err != nil {
		h.t.Fatalf("%s target=%q: %v", a.Kind, a.Target, err)
	}
	return r
}

func (h *g07g08Harness) fails(a Action) {
	h.t.Helper()
	h.seq++
	a.ID = fmt.Sprintf("g07-g08-reject-%d", h.seq)
	a.Expected = h.e.Snapshot().Revision
	if _, err := h.e.Dispatch(a); err == nil {
		h.t.Fatalf("%s target=%q unexpectedly succeeded", a.Kind, a.Target)
	}
}

func operationByID(id string) (campaignOperationSpec, bool) {
	for _, list := range [][]campaignOperationSpec{g07Operations, g08Operations, optionalOperations} {
		for _, op := range list {
			if op.ID == id {
				return op, true
			}
		}
	}
	return campaignOperationSpec{}, false
}

func (h *g07g08Harness) readLatestUnreadMail() {
	h.t.Helper()
	mails := h.e.Snapshot().Apps.Mail
	for i := len(mails) - 1; i >= 0; i-- {
		if !mails[i].Read && mails[i].Folder == "Inbox" {
			h.run(Action{Kind: "mail.read", Target: mails[i].ID})
			return
		}
	}
	h.t.Fatal("expected an unread operation briefing in Secure Mail")
}

func (h *g07g08Harness) startCurrent() {
	h.t.Helper()
	m := h.e.Snapshot().Mission
	if m == nil || m.Status != "OFFERED" {
		h.t.Fatalf("expected an offered operation, got %#v", m)
	}
	h.readLatestUnreadMail()
	h.run(Action{Kind: "mission.accept", Enabled: true})
}

func (h *g07g08Harness) sealRoute(op campaignOperationSpec, route []string) {
	h.t.Helper()
	byID := map[string]campaignSourceSpec{}
	for _, source := range op.Sources {
		byID[source.ID] = source
	}
	for _, id := range route {
		source, ok := byID[id]
		if !ok {
			h.t.Fatalf("%s route references missing source %q", op.ID, id)
		}
		path := "/opt/bureau/" + op.ID + "/" + source.File
		h.run(Action{Kind: "file.read", Path: path})
	}
	for _, id := range route {
		source := byID[id]
		h.run(Action{Kind: "whaxon.validate", Target: source.Finding})
		h.run(Action{Kind: "whaxon.seal", Target: source.Finding})
	}
}

func (h *g07g08Harness) finishCurrent(op campaignOperationSpec, routeIndexes ...int) {
	h.finishCurrentOutcome(op, "", routeIndexes...)
}

func (h *g07g08Harness) finishCurrentOutcome(op campaignOperationSpec, outcome string, routeIndexes ...int) {
	h.t.Helper()
	h.startCurrent()
	if len(op.Routes) < 2 && !op.Final {
		h.t.Fatalf("%s has fewer than two independent routes", op.ID)
	}
	if op.RequireAllRoutes {
		for _, route := range op.Routes {
			h.sealRoute(op, route)
		}
	} else {
		index := 0
		if len(routeIndexes) > 0 {
			index = routeIndexes[0]
		}
		h.sealRoute(op, op.Routes[index%len(op.Routes)])
	}
	var options []campaignChoiceSpec
	if err := json.Unmarshal([]byte(h.run(Action{Kind: "mission.options"}).Output), &options); err != nil {
		h.t.Fatalf("decode mission options for %s: %v", op.ID, err)
	}
	if len(options) == 0 {
		h.t.Fatalf("%s has no authored operational choices", op.ID)
	}
	choice := options[0]
	if outcome != "" {
		found := false
		for _, candidate := range options {
			if candidate.Outcome == outcome {
				choice, found = candidate, true
				break
			}
		}
		if !found {
			h.t.Fatalf("%s does not author outcome %q", op.ID, outcome)
		}
	}
	preview := h.run(Action{Kind: "mission.preview", Target: choice.ID})
	token := preview.State.Mission.Pending
	if token == "" {
		h.t.Fatalf("%s did not issue a confirmation token", op.ID)
	}
	h.run(Action{Kind: "mission.confirm", Enabled: true, Text: token})
	h.run(Action{Kind: "mission.archive", Enabled: true})
	if _, err := Open(h.e.Snapshot(), nil); err != nil {
		h.t.Fatalf("persisted state after %s is invalid: %v", op.ID, err)
	}
	if !op.Final {
		h.run(Action{Kind: "campaign.next"})
	}
}

func (h *g07g08Harness) startG07() {
	h.startG07Outcome("handed-real")
}

func (h *g07g08Harness) startG07Outcome(outcome string) {
	h.t.Helper()
	h.run(Action{Kind: "campaign.start", Enabled: true})
	h.readLatestUnreadMail()
	h.run(Action{Kind: "mission.accept", Enabled: true})
	documents := []string{"lot17-a.txt", "lot17-b.txt"}
	if outcome == "leaked" || outcome == "gambled" { documents = documents[:1] }
	for _, p := range documents {
		h.run(Action{Kind: "file.read", Path: monacoRoot + "/" + p})
	}
	choice := map[string]string{"handed-real":"send-a", "sent-decoy":"send-b", "leaked":"leak-a", "gambled":"send-a"}[outcome]
	if choice == "" { h.t.Fatalf("unknown Monaco anchor outcome %q", outcome) }
	preview := h.run(Action{Kind: "mission.preview", Target: choice})
	h.run(Action{Kind: "mission.confirm", Enabled: true, Text: preview.State.Mission.Pending})
	h.run(Action{Kind: "mission.archive", Enabled: true})
	h.run(Action{Kind: "campaign.next"})
}

func campaignStatus(t *testing.T, h *g07g08Harness) map[string]any {
	t.Helper()
	raw := h.run(Action{Kind: "campaign.status"}).Output
	var status map[string]any
	if err := json.Unmarshal([]byte(raw), &status); err != nil {
		t.Fatalf("decode campaign status %q: %v", raw, err)
	}
	return status
}

func TestG07G08SelectedOperationsArePlayableAndPersistent(t *testing.T) {
	h := newG07G08Harness(t)
	h.startG07()
	if len(g07Operations) != 10 || len(g08Operations) != 3 || len(optionalOperations) != 6 {
		t.Fatalf("selected launch content counts changed: G07=%d G08=%d optional=%d", len(g07Operations), len(g08Operations), len(optionalOperations))
	}
	ops := append(append([]campaignOperationSpec{}, g07Operations...), g08Operations...)
	for i, op := range ops {
		if got := h.e.Snapshot().Mission.ID; got != op.ID {
			h.t.Fatalf("sequence %d issued %s; want %s", i, got, op.ID)
		}
		if len(op.Routes) < 2 && !op.Final {
			h.t.Fatalf("%s lacks two independently authored evidence routes", op.ID)
		}
		for _, route := range op.Routes {
			origins := map[string]bool{}
			for _, sourceID := range route {
				for _, source := range op.Sources {
					if source.ID == sourceID {
						origins[source.Origin] = true
					}
				}
			}
			if len(route) < 2 || len(origins) != len(route) {
				h.t.Fatalf("%s route %v is not composed of independent sources", op.ID, route)
			}
		}
		h.finishCurrent(op, i%2)
	}
	status := campaignStatus(t, h)
	if status["Status"] != "COMPLETE" && status["Status"] != "COMPLETED" {
		h.t.Fatalf("campaign did not reach its authored ending state: %#v", status)
	}
	h.fails(Action{Kind: "campaign.next"})
}

func TestG07CampaignControlsAreAvailableThroughVirtualTerminal(t *testing.T) {
	h:=newG07G08Harness(t)
	h.startG07()
	status:=h.run(Action{Kind:"terminal.exec",Text:"campaign status"}).Output
	if !strings.Contains(status,"m02-false-provenance") {t.Fatalf("terminal campaign status omitted next operation: %s",status)}
	options:=h.run(Action{Kind:"terminal.exec",Text:"mission options"}).Output
	var decoded []campaignChoiceSpec
	if err:=json.Unmarshal([]byte(options),&decoded);err!=nil||len(decoded)!=2 {t.Fatalf("terminal mission options missing: %q, %v",options,err)}
}

func TestG07M08IdentityAndM16ViennaDisclosureAreEvidenceGated(t *testing.T) {
	h := newG07G08Harness(t)
	h.startG07()
	for _, op := range g07Operations {
		if op.ID == "m08-tangier-shipment" {
			h.startCurrent()
			var initialOptions []campaignChoiceView
			if err:=json.Unmarshal([]byte(h.run(Action{Kind:"mission.options"}).Output),&initialOptions);err!=nil{h.t.Fatal(err)}
			for _,choice:=range initialOptions{if choice.Enabled{h.t.Fatalf("Tangier decision enabled before evidence: %#v",choice)}}
			before := h.run(Action{Kind: "marlowe.chat", Text: "Who are you?"}).Output
			var revealSource *campaignSourceSpec
			revealRoute := -1
			for i := range op.Sources {
				if strings.Contains(strings.ToLower(op.Sources[i].Text), "marlowe") || strings.Contains(strings.ToLower(op.Sources[i].Text), "nightingale") {
					revealSource = &op.Sources[i]
					for routeIndex, route := range op.Routes {
						for _, sourceID := range route {
							if sourceID == revealSource.ID {
								revealRoute = routeIndex
							}
						}
					}
					if revealRoute >= 0 {
						break
					}
				}
			}
			if revealSource == nil || revealRoute < 0 {
				h.t.Fatal("Tangier has no authored identity-reveal record")
			}
			if strings.Contains(strings.ToLower(before), "nightingale was marlowe") || strings.Contains(strings.ToLower(before), "identity confirmed") {
				h.t.Fatalf("Marlowe disclosed the campaign identity before an observed source: %s", before)
			}
			h.sealRoute(op, op.Routes[revealRoute])
			var readyOptions []campaignChoiceView
			if err:=json.Unmarshal([]byte(h.run(Action{Kind:"mission.options"}).Output),&readyOptions);err!=nil{h.t.Fatal(err)}
			for _,choice:=range readyOptions{if choice.ID=="confront-marlowe"&&!choice.Enabled{h.t.Fatal("Marlowe confrontation did not unlock after its exact evidence pair")}}
			after := h.run(Action{Kind: "marlowe.chat", Text: "Who are you?"}).Output
			if after == before {
				h.t.Fatalf("reading the authorized Tangier reveal did not change Marlowe's response: %q", after)
			}
			if strings.Contains(strings.ToLower(after), "nightingale operative") { h.t.Fatalf("Tangier disclosed a role that its records explicitly leave unresolved: %q",after) }
			options := []campaignChoiceSpec{}
			if err := json.Unmarshal([]byte(h.run(Action{Kind: "mission.options"}).Output), &options); err != nil {
				h.t.Fatal(err)
			}
			choice := ""
			for _, candidate := range options {
				if strings.Contains(candidate.ID, "confront") {
					choice = candidate.ID
					break
				}
			}
			if choice == "" {
				h.t.Fatal("Tangier confrontation branch is missing")
			}
			preview := h.run(Action{Kind: "mission.preview", Target: choice})
			h.run(Action{Kind: "mission.confirm", Enabled: true, Text: preview.State.Mission.Pending})
			h.run(Action{Kind: "mission.archive", Enabled: true})
			h.run(Action{Kind: "campaign.next"})
			continue
		}
		if op.ID == "m16-vienna-fixer" {
			h.finishCurrentOutcome(op, "vienna-met")
			answer:=h.run(Action{Kind:"marlowe.chat",Text:"Who are you?"}).Output
			if !strings.Contains(strings.ToLower(answer),"nightingale operative"){h.t.Fatalf("Vienna evidence did not unlock Marlowe's authorized disclosure: %q",answer)}
		} else {
			h.finishCurrent(op)
		}
	}
	status := campaignStatus(t, h)
	serialized, _ := json.Marshal(status)
	if !strings.Contains(string(serialized), "vienna-met") {
		h.t.Fatalf("M16 did not persist its canonical meeting outcome in campaign state: %s", serialized)
	}
}

func TestG07OptionalOperationsDoNotAdvanceMainCampaign(t *testing.T) {
	h := newG07G08Harness(t)
	h.startG07()
	before := campaignStatus(t, h)
	h.fails(Action{Kind: "mission.preview", Target: "send-report"})
	h.fails(Action{Kind: "campaign.side", Target: "side-01"})
	op := g07Operations[0]
	h.startCurrent()
	h.sealRoute(op, op.Routes[0])
	var options []campaignChoiceSpec
	if err := json.Unmarshal([]byte(h.run(Action{Kind: "mission.options"}).Output), &options); err != nil { h.t.Fatal(err) }
	preview := h.run(Action{Kind: "mission.preview", Target: options[0].ID})
	h.run(Action{Kind: "mission.confirm", Enabled: true, Text: preview.State.Mission.Pending})
	h.run(Action{Kind: "mission.archive", Enabled: true})
	afterMain := campaignStatus(t, h)
	mainIndex, _ := before["NextIndex"].(float64)
	mainIndexAfter, _ := afterMain["NextIndex"].(float64)
	h.fails(Action{Kind: "campaign.side", Target: "side-03"})
	h.run(Action{Kind: "campaign.side", Target: "side-01"})
	op, ok := operationByID("side-01")
	if !ok {
		h.t.Fatal("S01 was omitted from the authored optional catalog")
	}
	h.finishCurrent(op, 0)
	afterSide := campaignStatus(t, h)
	mainIndexSide, _ := afterSide["NextIndex"].(float64)
	if mainIndexSide != mainIndexAfter || mainIndexAfter <= mainIndex {
		h.Fatalf("optional operation changed main progression: before=%#v after-main=%#v after-side=%#v", before, afterMain, afterSide)
	}
	if afterSide["CurrentID"] != g07Operations[1].ID {
		h.Fatalf("side operation did not return to the same next main operation: %#v", afterSide)
	}
}

func TestG07ScopeSetbackRequiresRevisionAndPreservesObservedEvidence(t *testing.T) {
	h:=newG07G08Harness(t)
	h.startG07()
	op:=g07Operations[0]
	h.startCurrent()
	source:=op.Sources[0]
	h.run(Action{Kind:"file.read",Path:"/opt/bureau/"+op.ID+"/"+source.File})
	for i:=0;i<3;i++ {h.run(Action{Kind:"mission.connect",Target:"unassigned-02-false-provenance.example"})}
	if h.e.Snapshot().Mission.Status!="RECOVERY" {t.Fatal("scope violation did not create its authored recovery")}
	h.fails(Action{Kind:"mission.recover",Enabled:true})
	h.readLatestUnreadMail()
	h.run(Action{Kind:"mission.recover",Enabled:true})
	state:=h.e.Snapshot()
	if state.Mission.Status!="ACTIVE"||state.Mission.RecoveryCount!=1||!state.Investigation.Reads[source.ID] {t.Fatalf("recovery lost operation state: %#v",state.Mission)}
	h.fails(Action{Kind:"mission.recover",Enabled:true})
}

func TestG07G08IndependentContactsAndOptionalVanceDisclosure(t *testing.T) {
	h:=newG07G08Harness(t)
	h.startG07()
	for _,op:=range g07Operations {
		if op.ID=="m13-black-register" {h.finishCurrent(op);break}
		h.finishCurrent(op)
	}
	state:=h.e.Snapshot()
	if state.World==nil||len(state.World.Contacts["vance"].Messages)==0 {t.Fatal("G07 did not introduce the independent Profiler")}
	pastRegister := false
	for _,op:=range g07Operations {
		if op.ID == "m13-black-register" { pastRegister = true; continue }
		if !pastRegister { continue }
		if op.ID=="m16-vienna-fixer" {h.finishCurrentOutcome(op,"vienna-met")} else {h.finishCurrent(op)}
	}
	var m18 campaignOperationSpec
	for _,op:=range g08Operations {if op.ID=="m18-glass-house" {m18=op;break}}
	h.startCurrent()
	h.sealRoute(m18,m18.SupplementalRoutes[0])
	answer:=h.run(Action{Kind:"marlowe.chat",Text:"Who authorized Vance's operation?"}).Output
	if !strings.Contains(strings.ToLower(answer),"signatory remains sealed")||strings.Contains(strings.ToLower(answer),"vance was authorized by") {t.Fatalf("Vance attribution escaped its evidence boundary: %q",answer)}
	h.sealRoute(m18,m18.Routes[0])
	preview:=h.run(Action{Kind:"mission.preview",Target:m18.Choices[0].ID})
	h.run(Action{Kind:"mission.confirm",Enabled:true,Text:preview.State.Mission.Pending})
	h.run(Action{Kind:"mission.archive",Enabled:true})
	state=h.e.Snapshot()
	if state.Campaign.Flags["vance-disclosure"]=="" {t.Fatal("optional Vance disclosure was not persisted")}
	if len(state.World.Contacts["vance"].Messages)<2 {t.Fatalf("Vance did not respond to the optional disclosure: %#v",state.World.Contacts["vance"].Messages)}
}

func TestG08ArcticRequiresAllThreeSealsAndOffersThreeEndings(t *testing.T) {
	h := newG07G08Harness(t)
	h.startG07()
	for _, op := range g07Operations {
		h.finishCurrent(op)
	}
	for _, op := range g08Operations {
		if op.ID != "m30-arctic-station" {
			h.finishCurrent(op)
			continue
		}
		h.startCurrent()
		for _, route := range op.Routes[:2] {
			h.sealRoute(op, route)
		}
		h.fails(Action{Kind: "mission.preview", Target: "walk-away"})
		h.sealRoute(op, op.Routes[2])
		var options []campaignChoiceSpec
		if err := json.Unmarshal([]byte(h.run(Action{Kind: "mission.options"}).Output), &options); err != nil {
			h.t.Fatal(err)
		}
		outcomes := map[string]bool{}
		for _, choice := range options {
			outcomes[choice.Outcome] = true
		}
		for _, want := range []string{"ending-bureau", "ending-kessler", "ending-arctic-walk"} {
			if !outcomes[want] {
				h.Fatalf("Arctic ending %s missing from authored choices: %#v", want, options)
			}
		}
		preview := h.run(Action{Kind: "mission.preview", Target: "walk-away"})
		h.run(Action{Kind: "mission.confirm", Enabled: true, Text: preview.State.Mission.Pending})
		debrief := h.run(Action{Kind: "mission.debrief"}).Output
		if strings.TrimSpace(debrief) != "No message. Nothing happens." {
			h.Fatalf("walk ending should preserve the authored silence: %q", debrief)
		}
		h.run(Action{Kind: "mission.archive", Enabled: true})
		if h.e.Snapshot().Campaign == nil || h.e.Snapshot().Campaign.Ending != "ending-arctic-walk" { h.t.Fatalf("walk ending was not persisted: %#v", h.e.Snapshot().Campaign) }
		return
	}
	t.Fatal("M30 was not issued")
}

func TestG08EachEndingPersistsItsDispositionAndUnlocksFinalFavor(t *testing.T) {
	for _, outcome := range []string{"ending-bureau", "ending-kessler", "ending-arctic-walk"} {
		t.Run(outcome, func(t *testing.T) {
			h := newG07G08Harness(t)
			h.startG07()
			for _, op := range g07Operations { h.finishCurrent(op) }
			for _, op := range g08Operations {
				if !op.Final { h.finishCurrent(op); continue }
				h.startCurrent()
				for _, route := range op.Routes { h.sealRoute(op, route) }
				var options []campaignChoiceSpec
				if err := json.Unmarshal([]byte(h.run(Action{Kind:"mission.options"}).Output), &options); err != nil { t.Fatal(err) }
				var selected campaignChoiceSpec
				for _, candidate := range options { if candidate.Outcome == outcome { selected = candidate; break } }
				if selected.ID == "" { t.Fatalf("missing ending choice %q", outcome) }
				preview := h.run(Action{Kind:"mission.preview", Target:selected.ID})
				h.run(Action{Kind:"mission.confirm", Enabled:true, Text:preview.State.Mission.Pending})
				debrief := h.run(Action{Kind:"mission.debrief"}).Output
				if outcome == "ending-arctic-walk" && strings.TrimSpace(debrief) != "No message. Nothing happens." { t.Fatalf("walk ending lost its silence: %q", debrief) }
				h.run(Action{Kind:"mission.archive", Enabled:true})
				state := h.e.Snapshot()
				if state.Campaign.Status != "COMPLETE" || state.Campaign.Ending != outcome { t.Fatalf("ending not persisted: %#v", state.Campaign) }
				archive := state.CaseArchive[len(state.CaseArchive)-1]
				if archive.Closure == nil || archive.Closure.Outcome != outcome || !strings.Contains(archive.Report, outcome) && outcome != "ending-arctic-walk" { t.Fatalf("final disposition missing from immutable archive: %#v", archive.Closure) }
				if _, err := Open(state, nil); err != nil { t.Fatalf("saved state rejected after %s: %v", outcome, err) }
				response := h.run(Action{Kind:"marlowe.chat", Text:"Who has the evidence?"}).Output
				if response == "" || strings.Contains(strings.ToLower(response), "not recorded") { t.Fatalf("Marlowe did not reflect the final disposition: %q", response) }
				status := campaignStatus(t, h)
				available, _ := status["AvailableOptional"].([]any)
				unlocked := false
				for _, id := range available { if id == "side-25" { unlocked = true } }
				if !unlocked { t.Fatalf("S25 not unlocked after %s: %#v", outcome, status) }
				h.run(Action{Kind:"campaign.side", Target:"side-25"})
				if h.e.Snapshot().Mission.ID != "side-25" { t.Fatal("final optional operation did not start") }
				return
			}
			t.Fatal("M30 was not reached")
		})
	}
}

func TestG07G08CoversAllTwentyFourOriginalAnchorPaths(t *testing.T) {
	monacoOutcomes := []string{"handed-real", "sent-decoy", "leaked", "gambled"}
	tangierOutcomes := []string{"pelican-documented", "marlowe-confronted"}
	endings := []string{"ending-bureau", "ending-kessler", "ending-arctic-walk"}
	for _, monacoOutcome := range monacoOutcomes {
		for _, tangierOutcome := range tangierOutcomes {
			for _, ending := range endings {
				t.Run(monacoOutcome+"/"+tangierOutcome+"/"+ending, func(t *testing.T) {
					h := newG07G08Harness(t)
					h.startG07Outcome(monacoOutcome)
					for i, op := range g07Operations {
						if op.ID == "m08-tangier-shipment" {
							h.startCurrent()
							route := 0
							choice := "document-pelican"
							if tangierOutcome == "marlowe-confronted" { route=2;choice="confront-marlowe" }
							h.sealRoute(op,op.Routes[route])
							preview:=h.run(Action{Kind:"mission.preview",Target:choice})
							h.run(Action{Kind:"mission.confirm",Enabled:true,Text:preview.State.Mission.Pending})
							h.run(Action{Kind:"mission.archive",Enabled:true})
							h.run(Action{Kind:"campaign.next"})
							continue
						}
						if op.ID=="m16-vienna-fixer" { h.finishCurrentOutcome(op,"vienna-met");continue }
						h.finishCurrent(op,i%2)
					}
					for _,op:=range g08Operations {
						if !op.Final {h.finishCurrent(op);continue}
						h.startCurrent();for _,route:=range op.Routes{h.sealRoute(op,route)}
						var choices []campaignChoiceSpec
						if err:=json.Unmarshal([]byte(h.run(Action{Kind:"mission.options"}).Output),&choices);err!=nil{t.Fatal(err)}
						selected:="";for _,choice:=range choices{if choice.Outcome==ending{selected=choice.ID}}
						if selected==""{t.Fatalf("ending %s is missing",ending)}
						preview:=h.run(Action{Kind:"mission.preview",Target:selected})
						h.run(Action{Kind:"mission.confirm",Enabled:true,Text:preview.State.Mission.Pending})
						h.run(Action{Kind:"mission.archive",Enabled:true})
					}
					state:=h.e.Snapshot()
					if state.Campaign==nil||state.Campaign.Status!="COMPLETE"||state.Campaign.Ending!=ending {t.Fatalf("anchor path did not reach requested ending: %#v",state.Campaign)}
					if _,err:=Open(state,nil);err!=nil{t.Fatalf("anchor path state is not persistent: %v",err)}
				})
			}
		}
	}
}
