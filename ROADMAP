# CODENAME: CIPHER — Revised Roadmap (v0.2.1)

> **What changed from v0.2:** Checkboxes now reflect reality (spec complete ≠ implementation complete). Ending canon restructured into mission endings vs. global failures vs. abandonment, with walk semantics resolved. `marlowe confront` added as explicit subcommand to prevent accidental narrative triggers. Findings seeding clarified as one-to-one. Vienna's second deduction path is now an in-world artifact (`kessler_dossier.txt`), not a hint. `ValidateMission` enforces all 7 authoring rules. Command count no longer hardcoded in tests. `cd ..` quirk documented.

---

## 1. Project Overview

A Bond-themed hacker game where the player is a freelance operative for a fictional intelligence agency. The terminal is their gadget. WHAXON is the agency-issued assessment platform. The handler, Marlowe, is sharp-tongued, fallible, and has her own agenda. The world remembers what the player does.

### 1.1 Core Design Rules

1. **The command doesn't solve the puzzle; knowing what to look for does.**
2. **Every key deduction is reachable from at least two independent source documents.** Mechanical gates (hashes, permissions, seals) may have single solutions.
3. **The handler never names the command.**
4. **Every irreversible choice manifests as a findable file in a later mission.**
5. **Every self-evolving element traces back to a player action.**
6. **Errors are information, not failures.**
7. **Silence is a deliberate state, not an absence of content.** Deliberate silence must be flagged; un-flagged silence is a content bug.

### 1.2 What This Game Is Not

- Not a real hacking tool
- Not a WHAXON tutorial
- Not a sandbox
- Not a multiplayer game
- Not a voice-acted experience

It is a short, tight, single-player narrative game that uses WHAXON's vocabulary and philosophy to make the player feel like a professional.

---

## 2. Revised Timeline (12 Weeks)

| Week | Milestone | Playtest? |
|---|---|---|
| 1–3 | Shell + Monaco playable end-to-end | No |
| 4 | **Playtest Monaco with 3 people** | **Yes** |
| 5 | Fix Monaco based on playtest | No |
| 6–7 | Tangier + Vienna | No |
| 8 | **Playtest Tangier + Vienna** | **Yes** |
| 9 | Fix based on playtest | No |
| 10 | Arctic + endings | No |
| 11 | **Full playtest, all four missions** | **Yes** |
| 12 | Polish + release | No |

**The critical rule:** If Monaco isn't fun at Week 4, do not build Tangier. Iterate Monaco until it is. A great 1-mission game beats a mediocre 4-mission game.

---

## 3. Phases (Revised Scope)

**Legend:** `[x]` = spec complete. `[ ]` = implementation pending.

### Phase 0: Foundations (Week 1, 3 days)

- [x] License decision
- [x] Go module layout
- [x] Terminal library selected
- [x] Data format selected
- [x] Interface spec locked (Section 4)
- [x] Mission-graph schema locked (Section 5)

### Phase 1: Shell (Week 1–2)

- [ ] Command parser with dispatch table
- [ ] Virtual filesystem
- [ ] Core commands: `ls`, `cd`, `cat`, `grep`
- [ ] Prompt state
- [ ] Tab completion
- [ ] Command history
- [ ] Save/load
- [ ] Informative error messages

### Phase 2: WHAXON Workflow (Week 2–3)

- [ ] Mission model
- [ ] Scope manager with fail-closed enforcement
- [ ] Findings seeded by file reads
- [ ] `validate` with three-tier verdicts
- [ ] `evidence` with SHA-256 sealing
- [ ] `report` with coverage gap tracking
- [ ] `[WHAXON]` output format
- [ ] Evidence chain verification

### Phase 3: Tension (Week 3)

- [ ] Heat system
- [ ] Time decrement in real wall-clock time
- [ ] Money flavor only
- [ ] Consequence injection
- [ ] Ambient files

### Phase 4: Handler (Week 3)

- [ ] Marlowe state machine
- [ ] Tiered hints (1–4)
- [ ] Idle watcher
- [ ] Stuck detection
- [ ] Deliberate silence via `intentional_silence: true`
- [ ] Defensive mode
- [ ] Handler lines never name commands

### Phase 5: Content (Week 6–10)

- [ ] Monaco (Week 1–3)
- [ ] Tangier (Week 6)
- [ ] Vienna (Week 7)
- [ ] Arctic (Week 10)

### Phase 6: Polish (Week 11–12)

- [ ] `go:embed` for missions
- [ ] Cross-platform saves
- [ ] Sound toggle
- [ ] Notebook
- [ ] Missions list
- [ ] Help command
- [ ] CI validation test (Section 8)
- [ ] Playtest
- [ ] Release

## 4. Interface Spec

### 4.1 Prompt

    [host] [user] $ 

Local: `[home] [operative] $`
Target: `[monaco-gala-archive] [guest] $`

### 4.2 Command Set (Canonical)

| Command | Usage | Available when | Error if unavailable |
|---|---|---|---|
| `ls` | `ls [path]` | Always | — |
| `cd` | `cd [host\|dir]` | Always | — |
| `cat` | `cat <file>` | Always | — |
| `grep` | `grep <pattern> <file>` | After first brief is read | `grep: search index not provisioned. Read your contract brief to load indexing.` |
| `scope` | `scope` | After contract accepted | `No active contract.` |
| `missions` | `missions` | Always | — |
| `findings` | `findings` | When current mission has `findings_on_read` AND at least one seeded | `No findings recorded. Findings are created when you read evidence-bearing files.` |
| `validate` | `validate <finding-id>` | After `findings` returns results | `Finding <id> not found.` |
| `evidence` | `evidence [seal <id>]` | When at least one `VERIFIED` finding exists | `Cannot seal unverified finding.` |
| `report` | `report` | When at least one seal exists | `Report incomplete. Coverage gaps: N.` |
| `marlowe` | `marlowe [confront]` | Always | `Handler unavailable.` (sometimes true) |
| `notebook` | `notebook [add\|delete\|clear]` | Always | — |
| `send` | `send <file>` | After reading at least one file | `send: no file selected. Read the target document first.` |
| `leak` | `leak <file>` | After reading at least one file | `leak: no file selected. Read the target document first.` |
| `sha256sum` | `sha256sum <file> [...]` | Always | — |
| `walk` | `walk` | Arctic only, after evidence sealed | `walk: nothing to walk away from.` |
| `sound` | `sound [on\|off]` | Always | — |
| `help` | `help [command]` | Always | — |
| `connect` | `connect <host>` | Alias for `cd` when host name collides with directory | — |
| `exit` | `exit` | Always | — |

### 4.3 `cd` Resolution Order

1. Directory in current host → navigate.
2. Known host → connect.
3. `..` → **go to root** (intentional quirk; see note below).
4. Else → `cd: <target>: no such directory or host`

**Quirk:** `cd ..` returns to the host's root directory, not the parent directory. This is intentional. The virtual filesystem is shallow (at most 3 levels), and jumping to root matches the "you are in a terminal, not a desktop" mental model. Documented so testers don't file it as a bug.

### 4.4 `marlowe` Subcommands

- `marlowe` — request hint (always valid).
- `marlowe confront` — trigger narrative confrontation. Only valid in Tangier after reading `photo_meta.txt`. Otherwise: `marlowe: there's nothing to confront her about yet.`

### 4.5 Output Format

**Data:** Plain text.

**Narrative:**

    [MARLOWE]: The buyer is theatrical. You'll see.

**Typing indicator (before deliberate silence):**

    [MARLOWE is typing...]

**System:**

    [WHAXON] validate finding-7f3a
      verdict: VERIFIED
      evidence: sha256:9c4f...e21a
      confidence: high
      sealed: false

**Finding seed notification:**

    [WHAXON] new finding: finding-pryce-confession

### 4.6 Error Philosophy

Every error tells the player something about the world.

- `grep` before brief: `grep: search index not provisioned. Read your contract brief to load indexing.`
- `cat` on protected: `Permission denied. This file is owned by: bureau-internal.`
- `validate` on unverifiable: `Insufficient evidence. Finding remains INCONCLUSIVE. Coverage gap recorded.`
- `cd` out of scope: `[WARNING] <host> is out of scope. heat: 1/3`

### 4.7 Help Behavior

- `help` lists commands without explaining (minimalism).
- `help <command>` shows usage line only.
- Unknown command: `<cmd>: command not found. type 'help'.`
- Wrong usage: `<cmd>: usage: <usage>. type 'help <cmd>'.`

## 5. Mission-Graph Schema (Revised)

### 5.1 Top-Level Structure

    mission:
      id: string
      title: string
      act: int
      location: string
      handler: string
      availability:
        requires_flags: []string
        excludes_flags: []string
      briefing:
        client: string
        objective: string
        codename: string
        scope:
          hosts: []string
        budget:
          time_minutes: int        # decrements in real wall-clock time
          money_usd: int           # flavor only in MVP
          heat_max: int            # out-of-scope threshold
      nodes: []
      edges: []
      findings_on_read: []        # findings seeded by file reads (one-to-one)
      endings: []                 # canonical mission ending list
      consequences: []

### 5.2 Node Types

| Type | Purpose | Example |
|---|---|---|
| `host` | Connectable system | `monaco-gala-archive` |
| `directory` | Folder | `/documents/` |
| `file` | Readable content | `seating_chart.txt` |
| `handler_line` | Triggered Marlowe utterance | "The buyer is theatrical" |
| `ambient` | Later-appearing file | `BUREAU_MEMO_Q4.log` |

**No `finding` node type.** Findings are seeded by `findings_on_read` blocks, not authored as nodes.

### 5.3 Node Definition

    - id: file-seating-chart
      type: file
      host: monaco-gala-archive
      path: /public/seating_chart.txt
      owner: gala-admin
      permissions: read
      deduction: true              # marks this node as a clue for a key deduction
      content: |
        ...
      clues:
        - id: clue-tenor-role
          text: "The Tenor is a role, not a name"
          hints_at: file-correspondence
      on_read:
        handler_line: line-marlowe-theatrical
        delay_seconds: 2

### 5.4 Edge Definition

    edges:
      - from: file-seating-chart
        to: file-correspondence
        via_clue: clue-tenor-role
        deduction: who_is_the_buyer    # deduction ID this edge supports

Multiple edges with the same `deduction` ID = multiple paths to the same deduction. **The authoring rule enforces ≥2 edges per deduction ID, not per node.**

### 5.5 Ending Definition

    endings:
      - id: ending-handed-real
        description: "Player sends the real document to the client"
        trigger:
          player_action: send
          file: real.pdf
        requires_read: [file-real, file-decoy]
        writes_flags: [ending-handed-real]
        consequence_nodes: [ambient-bureau-audit-flag, next-handler-cold]

**Ending count is canonical in YAML.** All prose references derive from the YAML.

### 5.6 Findings Seeding (One-to-One)

    findings_on_read:
      - file: file-pryce-confession
        finding:
          id: finding-pryce-confession
          observation: "Pryce admits to selling NIGHTINGALE intelligence"
          severity: critical
          truth: VERIFIED
          verifiable: true
          sibling_finding: ""      # required if truth == INCONCLUSIVE

**Seeding is one-to-one.** One `file` entry produces exactly one finding when that file is read. Reading `confession.txt` seeds `finding-pryce-confession` only. Each additional finding requires its own `file:` entry.

### 5.7 Handler Line (with Deliberate Silence)

    - id: line-real-read
      type: handler_line
      content: ""
      intentional_silence: true       # REQUIRED for empty content
      trigger:
        on_event: file_read
        node: file-real
      tier: 2

    - id: hint-vienna-2
      type: handler_line
      content: "A composite hash. The sha256 of both files, concatenated."
      trigger:
        on_event: idle
        idle_seconds: 180
      tier: 3
      solved_by: flag-composite-hash  # REQUIRED for idle-triggered hints

### 5.8 Authoring Rules (Enforced at Build Time)

1. Every `deduction` ID is supported by ≥2 edges from distinct source files.
2. Every idle-triggered handler hint has a `solved_by` flag.
3. Every ending writes ≥1 flag read by a later mission.
4. Every `INCONCLUSIVE` finding has a `sibling_finding` or a coverage gap recorded.
5. No handler line contains a command name (checked against `commandNames`).
6. Every handler line with `content == ""` has `intentional_silence: true`.
7. Every `send`/`leak` ending has a matching `requires_read` or `forbids_read` condition.

## 6. Budget Mechanics (Defined)

### 6.1 Heat

- Increments on every out-of-scope host entry.
- Threshold at `heat_max`: Marlowe warns.
- Threshold at `heat_max + 1`: mission fails, `ending-heat-failed` writes.
- Decrements: never. Tightening-only.

### 6.2 Time

- Decrements in **real wall-clock time** while the player is in an active mission.
- Every 60 seconds of wall-clock time spent in-mission reduces `time_minutes` by 1.
- At 0: mission fails, `ending-timeout` writes.
- Pauses when the player is at home or the shell is idle.
- Decrements: never. Tightening-only.

### 6.3 Money

- **Flavor only in MVP.**
- Shown in `scope` output.
- Not spent by any command.
- No failure condition.
- Reserved for future missions with NPC interactions.

---

## 7. Silence Contract (Defined)

### 7.1 Deliberate Silence

- **Author must set `intentional_silence: true`** on the handler line.
- **Engine behavior:**
  1. Print `[MARLOWE is typing...]`
  2. Wait 3 seconds
  3. Print nothing
  4. Set flag `flag-silence-observed`
- **Test:** `cat real.pdf` → typing indicator → 3s pause → nothing → flag set.

### 7.2 Non-Trigger Silence

- **If `content == ""` and `intentional_silence != true`:** build fails.
- **If a file has no `on_read` handler line:** engine prints nothing, no typing indicator. This is a "no line configured" state, not silence.

### 7.3 Player-Facing Distinction

- Deliberate silence: typing indicator, pause, flag set. Player knows Marlowe *chose* not to speak.
- Non-trigger: no indicator. Player knows there's nothing to react to.
- The distinction is testable: the typing indicator only appears for `intentional_silence: true`.

---

## 8. CI Validation

### 8.1 The Test

    // data/missions/validate_test.go
    package missions

    import (
        "testing"
        "cipher/internal/engine"
    )

    func TestAllMissionsValid(t *testing.T) {
        state := engine.NewWorldState()
        if err := engine.LoadMissions(state, "."); err != nil {
            t.Fatalf("mission load failed: %v", err)
        }

        for id, m := range state.Missions {
            t.Run(id, func(t *testing.T) {
                if err := engine.ValidateMission(m); err != nil {
                    t.Fatal(err)
                }
            })
        }
    }

### 8.2 The Validation Function (All 7 Rules)

    func ValidateMission(m *Mission) error {
        // Rule 1: deductions have ≥2 edges
        deductions := make(map[string]int)
        for _, e := range m.Edges {
            if e.Deduction != "" {
                deductions[e.Deduction]++
            }
        }
        for id, count := range deductions {
            if count < 2 {
                return fmt.Errorf("deduction %q has only %d edge(s)", id, count)
            }
        }

        // Rule 2: idle-triggered hints have solved_by
        for _, n := range m.Nodes {
            if n.Type != "handler_line" || n.Trigger.OnEvent != "idle" {
                continue
            }
            if n.SolvedBy == "" {
                return fmt.Errorf("hint %q has no solved_by flag", n.ID)
            }
        }

        // Rule 3: endings write flags
        for _, e := range m.Endings {
            if len(e.WritesFlags) == 0 {
                return fmt.Errorf("ending %q writes no flags", e.ID)
            }
        }

        // Rule 4: INCONCLUSIVE findings have siblings or coverage gaps
        for _, f := range m.FindingsOnRead {
            if f.Finding.Truth == "INCONCLUSIVE" && f.Finding.SiblingFinding == "" {
                return fmt.Errorf("inconclusive finding %q has no sibling or coverage gap", f.Finding.ID)
            }
        }

        // Rule 5: no command names in handler lines
        for _, n := range m.Nodes {
            if n.Type != "handler_line" {
                continue
            }
            for _, cmd := range commandNames {
                if containsWord(n.Content, cmd) {
                    return fmt.Errorf("handler line %q contains command %q", n.ID, cmd)
                }
            }

            // Rule 6: silence must be declared
            if n.Content == "" && !n.IntentionalSilence {
                return fmt.Errorf("handler line %q has empty content but no intentional_silence flag", n.ID)
            }
        }

        // Rule 7: send/leak endings have requires_read or forbids_read
        for _, e := range m.Endings {
            if e.Trigger.PlayerAction != "send" && e.Trigger.PlayerAction != "leak" {
                continue
            }
            if len(e.RequiresRead) == 0 && len(e.ForbidsRead) == 0 {
                return fmt.Errorf("ending %q (send/leak) has neither requires_read nor forbids_read", e.ID)
            }
        }

        return nil
    }

### 8.3 CI Integration

    # .github/workflows/ci.yml
    - name: Validate missions
      run: go test ./data/missions/...

    - name: Build
      run: go build -o cipher ./cmd/cipher

The build does not proceed if validation fails. Broken missions cannot ship.

## 9. Clue Redundancy Table (All Missions)

### 9.1 Monaco — Key Deductions

| Deduction | Path A | Path B |
|---|---|---|
| The buyer uses an opera alias | `seating_chart.txt`: "The Tenor" | `correspondence.txt`: "I sign with opera characters" |
| The alias is Violetta | `correspondence.txt`: "This time: Violetta" | `access_log.txt`: guest-14 accessed at 03:47; guest-14 is "V." |
| The archive is at `/private/violetta` | `correspondence.txt` names Violetta | `access_log.txt` timestamp traces to archive path |

**Gates (single-path, allowed):** none.

### 9.2 Tangier — Key Deductions

| Deduction | Path A | Path B |
|---|---|---|
| Container 4471-2 is unregistered | `containers.txt`: "NOT REGISTERED" | `zone_access.log`: 4471-2 entered free zone |
| Pryce is the director | `zone_access.log`: "director: Pryce, R." | `shell_co_7.txt`: "Director: Pryce, R." |
| Kessler is in Vienna | `shell_co_7.txt`: "Address: Vienna" | `vienna_addr.txt`: "Kontakt: Kessler" |
| NIGHTINGALE is a person | `crate_4471_2.log`: "Archive name: NIGHTINGALE" | `nightingale_fragment.txt`: "operative: M." |

**Gates:** none.

### 9.3 Vienna — Key Deductions

| Deduction | Path A | Path B |
|---|---|---|
| Kessler requires proof of non-Bureau | `contact.txt`: "Prove you're not them" | `kessler_dossier.txt`: "Requires cryptographic proof" |
| The proof is a composite hash | `contact.txt`: "send a composite hash" | `kessler_dossier.txt`: "composite hash of two independently sourced evidence artifacts" |

**Gates (single-path, allowed):** computing the hash via `sha256sum`. Mechanical, not a deduction.

**Hints** (tier 3, only if stuck) remain available but are no longer counted as deduction paths.

### 9.4 Arctic — Key Deductions

| Deduction | Path A | Path B |
|---|---|---|
| Pryce is at the station | `station_log.txt`: "Pryce arrives" | `terminal.txt`: "I know you're here" |
| Pryce sold the real intelligence | `confession.txt` explicit | `terminal.txt`: "The evidence you have is real" |
| Evidence must be sealed | `terminal.txt`: "Seal it" | `hint-arctic-2` (tier 3) |

**Gates:** evidence sealing is a mechanical gate. Three findings must be sealed, each from a distinct file.

---

## 10. Ending Canon (Revised)

### 10.0 Taxonomy

**Mission endings** are narrative outcomes specific to a mission.
**Global failures** are budget/threshold states that can occur in any mission.
**Abandonment** is a player action that exits a mission without a narrative ending.

### 10.1 Monaco — Mission Endings (4)

| ID | Trigger | Requires | Flag |
|---|---|---|---|
| `ending-handed-real` | `send real.pdf` | both files read | `ending-handed-real` |
| `ending-sent-decoy` | `send decoy.pdf` | both files read | `ending-sent-decoy` |
| `ending-leaked` | `leak real.pdf` | — | `ending-leaked` |
| `ending-gambled` | `send real.pdf` | decoy NOT read | `ending-gambled` |

### 10.2 Tangier — Mission Endings (2)

| ID | Trigger | Flag |
|---|---|---|
| `ending-tangier-documented` | `report` | `ending-tangier-documented` |
| `ending-tangier-confronted` | `marlowe confront` after reading `photo_meta.txt` | `ending-tangier-confronted` |

### 10.3 Vienna — Mission Endings (1)

| ID | Trigger | Flag |
|---|---|---|
| `ending-vienna-met` | `report` after reading `testimony.txt` | `ending-vienna-met` |

### 10.4 Arctic — Mission Endings (3)

| ID | Trigger | Requires | Flag |
|---|---|---|---|
| `ending-arctic-bureau` | `report` | sealed chain | `ending-arctic-bureau` |
| `ending-arctic-kessler` | `send evidence_chain.json` | sealed chain | `ending-arctic-kessler` |
| `ending-arctic-walk` | `walk` | sealed chain | `ending-arctic-walk` |

### 10.5 Global Failures (any mission)

| ID | Trigger | Flag |
|---|---|---|
| `ending-timeout` | `time_minutes` hits 0 | `ending-timeout` |
| `ending-heat-failed` | `heat` exceeds `heat_max` | `ending-heat-failed` |

### 10.6 Totals

- **Mission endings:** 10 (4 Monaco + 2 Tangier + 1 Vienna + 3 Arctic)
- **Global failures:** 2
- **Total canonical states:** 12

### 10.7 Walk Semantics (Resolved)

`walk` is **only available when the evidence chain is sealed**. It is a mission ending, not an abandonment.

- In any other mission or state, `walk` returns: `walk: nothing to walk away from.`
- In Arctic with sealed chain, `walk` writes `ending-arctic-walk` and prints the walk epilogue (`No message. Nothing happens.`).
- The test that verifies the "Nothing happens" output is testing the epilogue, not the absence of an ending.

## 11. Project Structure

    cipher/
    ├── go.mod
    ├── go.sum
    ├── cmd/cipher/main.go
    ├── internal/
    │   ├── engine/       (state, loader, graph, validate, save, consequences)
    │   ├── handler/      (marlowe)
    │   ├── shell/        (shell, reader, parser, complete, stuck, progress, commands/*)
    │   └── sound/
    └── data/missions/
        ├── midnight-auction.yaml
        ├── tangier-shipment.yaml
        ├── vienna-fixer.yaml
        ├── arctic-station.yaml
        └── validate_test.go

---

## 12. Build & Test

    cd cipher
    go mod init cipher
    go get gopkg.in/yaml.v3
    go get github.com/chzyer/readline

    # Validate missions before building
    go test ./data/missions/...

    # Build
    go build -o cipher ./cmd/cipher
    ./cipher

---

## 13. Test Checklist (Revised)

### Test 1: Fresh Start

| # | Command | Expected |
|---|---|---|
| 1.1 | `ls` | `inbox/  notes/  tools/` |
| 1.2 | `grep foo bar` (before brief) | `grep: search index not provisioned. Read your contract brief to load indexing.` |
| 1.3 | `cat inbox/brief_midnight-auction.txt` | Brief + Marlowe line |
| 1.4 | `grep foo bar` (after brief) | `0 matches. 3 files hidden (permission denied).` |
| 1.5 | `help` | Lists all registered commands. Count derived from `len(commandNames)`; test asserts non-empty and includes `ls`, `cd`, `cat`, `grep`, `scope`, `report`, `marlowe`, `help`, `exit`. |

### Test 2: Monaco — Happy Path

| # | Command | Expected |
|---|---|---|
| 2.1 | `cd monaco-gala-archive` | Prompt changes |
| 2.2 | `cd /public` | Prompt changes |
| 2.3 | `cat seating_chart.txt` | Content + `[MARLOWE]: The buyer is theatrical` |
| 2.4 | `cat correspondence.txt` | Content + `[MARLOWE]: Violetta` |
| 2.5 | `cd /private/violetta` | `[MARLOWE]: That's it.` |
| 2.6 | `cat decoy.pdf` | Content + `[MARLOWE]: Too clean` |
| 2.7 | `cat real.pdf` | `[MARLOWE is typing...]` + 3s + nothing + `flag-silence-observed` |
| 2.8 | `send real.pdf` | `[MARLOWE]: Clean job` + `ending-handed-real` |

### Test 3: Monaco — Silent Non-Trigger

| # | Command | Expected |
|---|---|---|
| 3.1 | `cat decoy.pdf` | Content + Marlowe line (not silence) |
| 3.2 | Verify no `[MARLOWE is typing...]` appeared | Pass |

### Test 4: Monaco — Gambled

| # | Command | Expected |
|---|---|---|
| 4.1 | Read only `real.pdf` | |
| 4.2 | `send real.pdf` | `ending-gambled` (not `ending-handed-real`) |

### Test 5: Monaco — Timeout

| # | Command | Expected |
|---|---|---|
| 5.1 | Enter mission, wait 46 real minutes | `time_minutes` hits 0 |
| 5.2 | Any command | `ending-timeout` writes |

### Test 6: Monaco — Heat Failure

| # | Command | Expected |
|---|---|---|
| 6.1 | `cd wrong-host` three times | heat: 3/3, warning |
| 6.2 | `cd wrong-host` once more | `ending-heat-failed` writes |

### Test 7: Tangier — Confrontation

| # | Command | Expected |
|---|---|---|
| 7.1 | `marlowe confront` before reading `photo_meta.txt` | `marlowe: there's nothing to confront her about yet.` |
| 7.2 | Read `photo_meta.txt` | |
| 7.3 | `marlowe` | Normal hint (no confrontation) |
| 7.4 | `marlowe confront` | Confrontation scene + `ending-tangier-confronted` |

### Test 8: `cd` Collision

| # | Command | Expected |
|---|---|---|
| 8.1 | In `/public`, there is a directory `monaco-gala-archive` | |
| 8.2 | `cd monaco-gala-archive` | Navigates to directory, not host |
| 8.3 | `connect monaco-gala-archive` | Connects to host |

### Test 9: Findings Seeding

| # | Command | Expected |
|---|---|---|
| 9.1 | In Monaco (no `findings_on_read`) run `findings` | `No findings recorded. Findings are created when you read evidence-bearing files.` |
| 9.2 | In Arctic, `cat confession.txt` | `[WHAXON] new finding: finding-pryce-confession` |
| 9.3 | `findings` | Lists 1 finding |
| 9.4 | `cat terminal.txt` | `[WHAXON] new finding: finding-pryce-terminal` |
| 9.5 | `findings` | Lists 2 findings |
| 9.6 | `cat station_log.txt` | `[WHAXON] new finding: finding-station-log` |
| 9.7 | `findings` | Lists 3 findings |

### Test 10: Arctic — Walk Ending

| # | Command | Expected |
|---|---|---|
| 10.1 | Complete Arctic through evidence sealing | |
| 10.2 | `walk` | Prints walk epilogue (`No message. Nothing happens.`) + `ending-arctic-walk` writes |
| 10.3 | `cat inbox/epilogue.txt` | `NO MESSAGE` (walk epilogue content) |
| 10.4 | `walk` before sealing evidence | `walk: nothing to walk away from.` |

### Test 11: CI Validation

| # | Action | Expected |
|---|---|---|
| 11.1 | Introduce a handler line with empty content and no `intentional_silence` | `go test ./data/missions/...` fails |
| 11.2 | Add a deduction with only 1 edge | `go test` fails |
| 11.3 | Add an idle hint without `solved_by` | `go test` fails |
| 11.4 | Revert changes | `go test` passes |

## 14. Post-MVP (Scoped)

### v1.1 (2 weeks)

- 2 extra missions (Marrakech, Prague)
- Statistics tracking (commands run, time spent, findings sealed)

### v1.2 (2 weeks)

- Multiple save slots
- Community mission YAML format documented
- 1 community-authored mission bundled

### v2.0 (6 weeks)

- Loopback web UI (WHAXON-style)
- Mission authoring tool (graphical)

**Not in scope:** multiplayer, real WHAXON integration, voice acting, soundtrack. These are different products.

---

## 15. What Makes This Game Work

| Element | Source | Why It Works |
|---|---|---|
| Terminal interface | Hacknet | Immersive, feels like hacking |
| World logic | Uplink | Consequences exist, world remembers |
| Handler | Bond / Le Carré | Emotional anchor, fallible guide |
| WHAXON workflow | Real tool | Authentic, professional, demonstrates value |
| Puzzle design | Detective games | Aha moments, tolerable failure |
| Consequence injection | RimWorld | World feels alive, choices matter |
| Evidence chain | WHAXON | Endgame ritual, proof of work |
| Canonical endings | Design discipline | No spec drift, no contradictions |
| CI validation | Go testing | Broken content cannot ship |

---

## 16. The One-Sentence Pitch

**A Bond-themed hacking game where you play a freelance operative using WHAXON, a real security assessment platform, to prove what's true—and discover the agency you work for is selling the truth.**

---

## 17. Appendix: What Changed

### v0.2 → v0.2.1

| Area | v0.2 | v0.2.1 |
|---|---|---|
| Checkboxes | All `[x]` regardless of status | `[x]` for spec, `[ ]` for implementation |
| Ending canon | Monaco "4 endings" but canon had 6 total | Mission endings vs. global

