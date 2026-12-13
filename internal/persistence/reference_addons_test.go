package persistence

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/andreipath26/CYPHER/internal/engine"
)

var referencePackageID = regexp.MustCompile(`^[a-z][a-z0-9-]{0,30}\.[a-z][a-z0-9-]{0,30}$`)
var referenceColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

type referenceManifest struct {
	SchemaVersion int               `json:"schema_version"`
	ID            string            `json:"id"`
	Type          string            `json:"type"`
	Version       string            `json:"version"`
	Author        string            `json:"author"`
	License       string            `json:"license"`
	Description   string            `json:"description"`
	API           struct{ Min, Max int } `json:"api"`
	Dependencies  []string          `json:"dependencies"`
	Conflicts     []string          `json:"conflicts"`
	Permissions   []string          `json:"permissions"`
	ContentFiles  map[string]string `json:"content_files"`
	Signature     *string           `json:"signature"`
}

type referenceCampaign struct {
	SchemaVersion int `json:"schema_version"`
	CampaignID    string `json:"campaign_id"`
	Title         string `json:"title"`
	Description   string `json:"description"`
	StartMission  string `json:"start_mission"`
	Missions []struct {
		ID string `json:"id"`
		Title string `json:"title"`
		Act int `json:"act"`
		Location string `json:"location"`
		Objective string `json:"objective"`
		Requires []string `json:"requires"`
		Sources []struct { ID, Origin, Path string } `json:"sources"`
		Routes [][]string `json:"routes"`
		Outcomes []string `json:"outcomes"`
	} `json:"missions"`
	Edges []struct { From, To, When string } `json:"edges"`
	Endings []string `json:"endings"`
}

type referenceApp struct {
	SchemaVersion int `json:"schema_version"`
	ID string `json:"id"`
	Title string `json:"title"`
	Description string `json:"description"`
	Screens []struct {
		ID string `json:"id"`
		Title string `json:"title"`
		Components []struct {
			ID string `json:"id"`
			Type string `json:"type"`
			Action string `json:"action"`
			Text string `json:"text"`
			Label string `json:"label"`
		} `json:"components"`
	} `json:"screens"`
	Actions []string `json:"actions"`
}

type referenceSkin struct {
	SchemaVersion int `json:"schema_version"`
	ID string `json:"id"`
	Title string `json:"title"`
	Tokens map[string]string `json:"tokens"`
	Typography struct { Scale string `json:"scale"`; FontFamily string `json:"font_family"` } `json:"typography"`
	Assets []string `json:"assets"`
}

type referenceHandler struct {
	SchemaVersion int `json:"schema_version"`
	ID string `json:"id"`
	Name string `json:"name"`
	Summary string `json:"summary"`
	Compatibility struct { Scope string `json:"scope"`; CanonicalMarlowe string `json:"canonical_marlowe"` } `json:"compatibility"`
	Persona struct { Voice string `json:"voice"`; Limits []string `json:"limits"` } `json:"persona"`
	KnowledgePolicy struct { Source string `json:"source"`; RequireObserved bool `json:"require_observed_source_for_case_facts"`; SpoilerBoundary string `json:"spoiler_boundary"` } `json:"knowledge_policy"`
	Memory struct { ProfileScoped bool `json:"profile_scoped"`; Remember []string `json:"remember"`; ExportRequiresConfirmation bool `json:"export_requires_confirmation"` } `json:"memory"`
	Rules []struct { ID string `json:"id"`; Event string `json:"event"`; Reply string `json:"reply"` } `json:"rules"`
	Executable bool `json:"executable"`
}

func decodeReference[T any](t *testing.T, data []byte) T {
	t.Helper()
	var value T
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&value); err != nil { t.Fatalf("invalid reference JSON: %v", err) }
	return value
}

// This checks example package contracts independently from the theme-only
// runtime. Other pack kinds remain examples, not installable engine APIs.
func TestReferenceAddonManifestsAndContentGraph(t *testing.T) {
	root := filepath.Join("..", "..", "examples", "reference-addons")
	entries, err := os.ReadDir(root)
	if err != nil { t.Fatal(err) }
	seenTypes := map[string]bool{}
	payloads := map[string]map[string][]byte{}
	manifests := map[string]referenceManifest{}
	for _, entry := range entries {
		if !entry.IsDir() { continue }
		dir := filepath.Join(root, entry.Name())
		manifestBytes, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
		if err != nil { t.Fatal(err) }
		m := decodeReference[referenceManifest](t, manifestBytes)
		if m.SchemaVersion != 1 || !referencePackageID.MatchString(m.ID) || m.Version != "1.0.0" || m.Author == "" || m.License == "" || m.API.Min != 1 || m.API.Max != 1 || len(m.ContentFiles) == 0 || m.Signature != nil {
			t.Fatalf("invalid manifest in %s", entry.Name())
		}
		if seenTypes[m.Type] { t.Fatalf("duplicate example type %q", m.Type) }
		seenTypes[m.Type] = true
		dataByPath := map[string][]byte{}
		for path, digest := range m.ContentFiles {
			if !fs.ValidPath(path) || strings.HasPrefix(path, "/") || strings.Contains(path, "\\") { t.Fatalf("unsafe package path %q", path) }
			data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(path)))
			if err != nil { t.Fatalf("%s content %s: %v", m.ID, path, err) }
			sum := sha256.Sum256(data)
			if digest != hex.EncodeToString(sum[:]) { t.Fatalf("content digest mismatch: %s/%s", m.ID, path) }
			text := strings.ToLower(string(data))
			for _, forbidden := range []string{"javascript:", "<script", "os/exec", "hostcommand", "shellcommand", "external_url", "http://", "https://"} {
				if strings.Contains(text, forbidden) { t.Fatalf("unsafe executable or remote content %q in %s/%s", forbidden, m.ID, path) }
			}
			dataByPath[path] = data
		}
		payloads[m.ID] = dataByPath
		manifests[m.ID] = m
	}
	for _, typ := range []string{"campaign", "app-tool", "skin", "alternate-handler"} { if !seenTypes[typ] { t.Fatalf("missing reference pack type %q", typ) } }

	campaign := decodeReference[referenceCampaign](t, payloads["reference.harbor-ledger"]["campaign.json"])
	if campaign.SchemaVersion != 1 || campaign.CampaignID != "reference.harbor-ledger" || len(campaign.Missions) < 2 { t.Fatal("invalid reference campaign") }
	missions := map[string]bool{}
	for _, mission := range campaign.Missions {
		if mission.ID == "" || missions[mission.ID] { t.Fatalf("duplicate/empty campaign mission %q", mission.ID) }
		missions[mission.ID] = true
	}
	if !missions[campaign.StartMission] { t.Fatal("start mission missing from graph") }
	for _, mission := range campaign.Missions {
		for _, required := range mission.Requires { if !missions[required] { t.Fatalf("%s requires unknown mission %s", mission.ID, required) } }
		sourceIDs, origins := map[string]string{}, map[string]bool{}
		for _, source := range mission.Sources {
			if source.ID == "" || source.Origin == "" || sourceIDs[source.ID] != "" { t.Fatalf("invalid or duplicate source in %s", mission.ID) }
			sourceIDs[source.ID] = source.Origin
			if _, ok := payloads[campaign.CampaignID][source.Path]; !ok { t.Fatalf("missing source payload %s", source.Path) }
		}
		if len(mission.Routes) == 0 { t.Fatalf("mission %s has no corroboration route", mission.ID) }
		for _, route := range mission.Routes {
			if len(route) < 2 { t.Fatalf("mission %s has a single-source route", mission.ID) }
			origins = map[string]bool{}
			for _, source := range route { origin, ok := sourceIDs[source]; if !ok { t.Fatalf("route in %s references unknown source %s", mission.ID, source) }; origins[origin] = true }
			if len(origins) < 2 { t.Fatalf("route in %s lacks independent origins", mission.ID) }
		}
	}
	for _, edge := range campaign.Edges { if !missions[edge.From] || !missions[edge.To] { t.Fatalf("dangling campaign edge %+v", edge) } }
	for _, ending := range campaign.Endings { if !missions[ending] { t.Fatalf("unknown campaign ending %q", ending) } }
	reachable := map[string]bool{campaign.StartMission:true}
	for changed:=true; changed; { changed=false; for _, edge:=range campaign.Edges { if reachable[edge.From]&&!reachable[edge.To] { reachable[edge.To]=true;changed=true } } }
	for _, ending:=range campaign.Endings { if !reachable[ending] { t.Fatalf("ending %s is unreachable", ending) } }

	app := decodeReference[referenceApp](t, payloads["reference.dossier-desk"]["app.json"])
	allowedActions := map[string]bool{"whaxon.findings":true,"whaxon.catalog":true}
	for _, action := range app.Actions { if !allowedActions[action] { t.Fatalf("app declares unapproved typed action %q", action) } }
	allowedComponents := map[string]bool{"text":true,"record-list":true,"action-button":true}
	for _, screen := range app.Screens { for _, component := range screen.Components { if !allowedComponents[component.Type] { t.Fatalf("unknown declarative component %q", component.Type) }; if component.Action != ""&&!allowedActions[component.Action] { t.Fatalf("unapproved component action %q", component.Action) } } }

	skin := decodeReference[referenceSkin](t, payloads["reference.harbor-night"]["skin.json"])
	if skin.SchemaVersion != 1 || len(skin.Tokens) < 4 || len(skin.Assets) != 0 { t.Fatal("skin must be token-only with no external assets") }
	for token, color := range skin.Tokens { if token == "" || !referenceColor.MatchString(color) { t.Fatalf("invalid skin token %s=%q", token, color) } }

	handler := decodeReference[referenceHandler](t, payloads["reference.handler-alba"]["handler.json"])
	if handler.SchemaVersion != 1 || handler.ID != "reference.handler-alba" || handler.Executable || handler.Compatibility.Scope != "modded-campaign-only" || handler.Compatibility.CanonicalMarlowe != "unchanged" || !handler.KnowledgePolicy.RequireObserved || handler.KnowledgePolicy.Source != "observed-records-and-authored-events-only" { t.Fatal("handler violates profile or knowledge boundary") }
	seenRules := map[string]bool{}
	for _, rule := range handler.Rules { if rule.ID == "" || seenRules[rule.ID] || rule.Event == "" || rule.Reply == "" { t.Fatalf("invalid handler rule %q", rule.ID) }; seenRules[rule.ID] = true }

	if len(manifests) != 4 { t.Fatalf("expected four packs, got %d", len(manifests)) }
}

func dispatchReference(t *testing.T, e *engine.Engine, id, kind string, extra engine.Action) engine.Result {
	t.Helper()
	a := extra
	a.ID = id
	a.Kind = kind
	a.Expected = e.Snapshot().Revision
	r, err := e.Dispatch(a)
	if err != nil { t.Fatalf("dispatch %s: %v", kind, err) }
	return r
}

func TestReferenceSkinSaveIsIsolatedFromStockProfile(t *testing.T) {
	profiles := NewProfiles(t.TempDir())
	modded, _, err := profiles.Open("harbor-mod")
	if err != nil { t.Fatal(err) }
	stock, _, err := profiles.Open("stock")
	if err != nil { t.Fatal(err) }
	stockBefore := stock.Snapshot()

	dispatchReference(t, modded, "boot", "boot", engine.Action{})
	dispatchReference(t, modded, "login", "login", engine.Action{})
	example := dispatchReference(t, modded, "skin-example", "terminal.exec", engine.Action{Text:"addon example"}).Output
	inspected := dispatchReference(t, modded, "skin-inspect", "addon.inspect", engine.Action{Text:example})
	var packageIdentity struct { Manifest struct { ID string } ; Digest string }
	if err := json.Unmarshal([]byte(inspected.Output), &packageIdentity); err != nil { t.Fatal(err) }
	if packageIdentity.Manifest.ID == "" || packageIdentity.Digest == "" { t.Fatal("example skin identity missing") }
	dispatchReference(t, modded, "skin-install", "addon.install", engine.Action{Text:example,Target:packageIdentity.Digest,Enabled:true})
	dispatchReference(t, modded, "skin-activate", "addon.activate", engine.Action{Target:packageIdentity.Manifest.ID,Enabled:true})

	moddedReload, _, err := profiles.Open("harbor-mod")
	if err != nil { t.Fatal(err) }
	installed := moddedReload.Snapshot().Addons
	if installed == nil || installed.Active != packageIdentity.Manifest.ID || !installed.Installed[packageIdentity.Manifest.ID].Enabled { t.Fatal("modded save did not retain the installed reference skin") }
	stockReload, _, err := profiles.Open("stock")
	if err != nil { t.Fatal(err) }
	if !reflect.DeepEqual(stockBefore, stock.Snapshot()) || !reflect.DeepEqual(stockBefore, stockReload.Snapshot()) { t.Fatal("modded package changed stock profile state or save") }
	if state := stockReload.Snapshot(); state.Addons != nil && (state.Addons.Active != "" || len(state.Addons.Installed) != 0) { t.Fatal("stock save inherited modded package state") }
	if moddedReload.Snapshot().Profile == stockReload.Snapshot().Profile { t.Fatal(fmt.Sprintf("profiles unexpectedly share identity %q", stockReload.Snapshot().Profile)) }
}
