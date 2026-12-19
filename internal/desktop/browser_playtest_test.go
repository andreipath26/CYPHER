package desktop

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/andreipath26/CYPHER/internal/engine"
	"github.com/andreipath26/CYPHER/internal/persistence"
)

// Browser playtest exercises the actual embedded assets and restricted Go bridge,
// with a test-only loopback transport in place of Wails. It creates a temporary
// profile and starts no real network simulation outside the game's engine.
// Run explicitly with CYPHER_BROWSER_PLAYTEST=1 and Playwright installed.
func TestDesktopMonacoBrowser(t *testing.T) {
	if os.Getenv("CYPHER_BROWSER_PLAYTEST") != "1" {
		t.Skip("opt-in browser playtest requires Playwright and a Chromium executable")
	}
	for _, route := range []string{"forensic", "social", "decoy", "leak", "gamble", "compact"} {
		t.Run(route, func(t *testing.T) {
			profiles := persistence.NewProfiles(t.TempDir())
			e, _, err := profiles.Open("playtest")
			if err != nil {
				t.Fatal(err)
			}
			b := NewWithProfiles(e, nil, profiles)
			assetFS := Assets()
			index, err := fs.ReadFile(assetFS, "index.html")
			if err != nil {
				t.Fatal(err)
			}
			page := strings.Replace(string(index), `<script src="desktop.js">`, `<script src="/qa-bridge.js"></script><script src="desktop.js">`, 1)
			if page == string(index) {
				t.Fatal("could not insert test bridge before desktop startup")
			}
			mux := http.NewServeMux()
			mux.HandleFunc("/qa-bridge.js", func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/javascript")
				fmt.Fprint(w, `window.go={desktop:{Bridge:Object.fromEntries(["Snapshot","Dispatch","DialogueMode","Profiles","RecoveryRequired","RecoveryStatus","SwitchProfile","TerminalDialogueText","BeginMarlowe","CancelMarlowe","FinishMarlowe","MarloweStatus"].map(method=>[method,async(...args)=>{const r=await fetch('/qa-bridge',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({method,args})});const result=await r.json();if(result.error)throw Error(result.error);return result.value;}]))}};`)
			})
			mux.HandleFunc("/qa-bridge", func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.Header.Get("Origin") != "http://"+r.Host || r.Header.Get("Content-Type") != "application/json" {
					http.Error(w, "test bridge rejects nonlocal request", http.StatusForbidden)
					return
				}
				r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
				var req struct {
					Method string
					Args   []json.RawMessage
				}
				if json.NewDecoder(r.Body).Decode(&req) != nil {
					http.Error(w, "invalid test request", http.StatusBadRequest)
					return
				}
				var value any
				var actionErr error
				var textArg string
				switch req.Method {
				case "Snapshot":
					value = b.Snapshot()
				case "DialogueMode":
					value = b.DialogueMode()
				case "Profiles":
					value, actionErr = b.Profiles()
				case "RecoveryRequired":
					value = b.RecoveryRequired()
				case "RecoveryStatus":
					value = b.RecoveryStatus()
				case "Dispatch":
					var a engine.Action
					if len(req.Args) != 1 || json.Unmarshal(req.Args[0], &a) != nil {
						actionErr = fmt.Errorf("invalid action")
					} else {
						value, actionErr = b.Dispatch(a)
					}
				case "SwitchProfile", "TerminalDialogueText", "BeginMarlowe", "CancelMarlowe", "FinishMarlowe", "MarloweStatus":
					if len(req.Args) != 1 || json.Unmarshal(req.Args[0], &textArg) != nil {
						actionErr = fmt.Errorf("invalid string argument")
						break
					}
					switch req.Method {
					case "SwitchProfile":
						value, actionErr = b.SwitchProfile(textArg)
					case "TerminalDialogueText":
						value, actionErr = b.TerminalDialogueText(textArg)
					case "BeginMarlowe":
						value, actionErr = b.BeginMarlowe(textArg)
					case "CancelMarlowe":
						actionErr = b.CancelMarlowe(textArg)
					case "FinishMarlowe":
						value, actionErr = b.FinishMarlowe(textArg)
					case "MarloweStatus":
						value, actionErr = b.MarloweStatus(textArg)
					}
				default:
					actionErr = fmt.Errorf("unknown bridge method")
				}
				res := map[string]any{"value": value}
				if actionErr != nil {
					res["error"] = actionErr.Error()
				}
				w.Header().Set("Content-Type", "application/json")
				if err := json.NewEncoder(w).Encode(res); err != nil {
					t.Errorf("encode bridge response: %v", err)
				}
			})
			files := http.FileServer(http.FS(assetFS))
			mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/" {
					w.Header().Set("Content-Type", "text/html; charset=utf-8")
					fmt.Fprint(w, page)
					return
				}
				files.ServeHTTP(w, r)
			})
			server := httptest.NewServer(mux)
			defer server.Close()
			cmd := exec.Command("node", "test/monaco-playwright.cjs", server.URL, route)
			combined, err := cmd.CombinedOutput()
			t.Logf("%s", combined)
			if err != nil {
				t.Fatal(err)
			}
			saved, recovery, err := profiles.Open("playtest")
			if err != nil || recovery {
				t.Fatalf("profile failed to reload: %v (recovered=%t)", err, recovery)
			}
			s := saved.Snapshot()
			if route == "compact" {
				if s.Mission == nil || s.Mission.Status != "ACTIVE" || s.Mission.Operations == nil || !s.Mission.Operations.Scanned["auction.example"] {
					t.Fatal("compact desktop could not perform opening operation")
				}
				return
			}
			if s.Campaign == nil || len(s.Campaign.Records) == 0 {
				t.Fatal("completed operation not found in reopened profile")
			}
			first := s.Campaign.Records[0]
			wantOutcome, wantRoute := "handed-real", route
			switch route {
			case "decoy":
				wantOutcome, wantRoute = "sent-decoy", ""
			case "leak":
				wantOutcome, wantRoute = "leaked", ""
			case "gamble":
				wantOutcome, wantRoute = "gambled", ""
			}
			if first.Outcome != wantOutcome || first.Route != wantRoute {
				t.Fatalf("incorrect archived outcome: %+v", first)
			}
		})
	}
}
