# CYPHER

**An offline espionage thriller experienced through an intelligence workstation.** Investigate conflicting records, follow human sources, uncover the Bureau's secrets and decide what to do with the truth. A Kali/Xfce-inspired fictional desktop is the interface, not a prerequisite for Linux expertise.

[Master roadmap](ROADMAP) · [Release strategy](docs/RELEASE_STRATEGY.md) · [Investigative experience](docs/INVESTIGATIVE_EXPERIENCE.md) · [Current implementation status](docs/IMPLEMENTATION_STATUS.md) · [Usage guide](docs/USER_GUIDE.md)

## Development status

G01–G04 launch engineering gates are closed. G05 (world and character intelligence) is in progress. This working branch adds a playable selected campaign through the three Arctic endings; G07/G08 Go tests and three-platform native acceptance are pending. Exact Monaco visual review and independent first-three-hours playtests remain open.

| Available in the development build | Scope |
|---|---|
| CYPHER OS | Boot/login, profiles, virtual files, four workspaces, windows, settings and recovery |
| Investigation | WHAXON, source provenance, evidence chain, document analysis, manual evidence board, proof, media annotations and reports |
| Applications | Terminal, File Manager, editor, document/photo viewers, Secure Mail, offline browser and local theme manager |
| Marlowe | Always-available terminal chat, original authored rules, contextual replies, preferences and optional proactive messages |
| Secure Messenger | Vance, Shaw and Ruiz, separate conversations and consented source consultations |
| Living world | Scheduled fictional mail/news, contact availability, calendar, credit ledger and optional favors |
| Campaign candidate | Monaco through selected Geneva, Paris, Marseille, Gibraltar, Tangier, Lisbon, Prague, Zurich, Salzburg, Vienna, The Hague, Svalbard and Arctic operations; six optional cases |

All gameplay files, targets, contacts and payments are simulated. No live network scanning, actual surveillance, host shell or real-world financial transactions.

## Approved desktop design

![CYPHER OS — approved Monaco workstation](docs/design/cypher_os_monaco_intelligence_workstation.png)

This image is the approved design reference, **not a screenshot of the current native build**. Exact seeded Monaco reproduction remains G06.

## Build and test

The root engine uses Go; the native Wails module has its own committed Go version and dependency checksums. Follow [workstation instructions](docs/WORKSTATION_MILESTONE.md) and [usage guide](docs/USER_GUIDE.md). Run root tests with:

```sh
go test ./...
go vet ./...
```

Native prerequisites and build flags are defined in the [native CI workflow](.github/workflows/native-candidate.yml). Development builds require platform webview prerequisites; release installers remain G10.

## Character intelligence

Marlowe's authored engine supports 57 categories, bounded contextual matching, persistent preferences and open-ended turn availability, not unlimited perfect recall or human-quality conversation. The first offline Qwen2.5-0.5B Q4_K_M candidate benchmark passed on Linux CI; an experimental opt-in native adapter has now been implemented; full 1,720-turn hybrid adapter comparison is in CI; authored rules remain the default. Older conversations are retained in bounded save-backed segments. See [dialogue evaluation](docs/MARLOWE_EVALUATION.md) and [G05 status](docs/G05_IMPLEMENTATION.md).

## Documentation

- [Architecture](docs/ARCHITECTURE.md), [game rules](docs/GAME_RULES.md), [visual contract](docs/UI_REFERENCE.md).
- [Gate ledger](docs/GATES.md), [G01](docs/G01_ACCEPTANCE.md), [G02](docs/G02_ACCEPTANCE.md), [G03](docs/G03_ACCEPTANCE.md), [G04](docs/G04_ACCEPTANCE.md), [G05 implementation](docs/G05_IMPLEMENTATION.md).
- [Marlowe](docs/MARLOWE.md), [character bible](docs/MARLOWE_CHARACTER.md), [intelligence assets](docs/INTELLIGENCE_ASSETS.md), [living world](docs/LIVING_WORLD.md).
- [Investigation authoring](docs/G04_AUTHORING.md), [theme package format](docs/G03_PACKAGES.md), [add-ons](docs/ADDONS.md), [campaign](docs/CAMPAIGN.md), [original mission specification](docs/archive/roadmap-v0.2.1.md).
- [Project rights notice](RIGHTS.md), [distribution clearance](docs/LICENSING.md).

## Verification

[Foundation CI](https://github.com/andreipath26/CYPHER/actions/runs/48961740812) · [Native CI](https://github.com/andreipath26/CYPHER/actions/runs/48961740818) · [Offline dialogue evaluation](https://github.com/andreipath26/CYPHER/actions/runs/48961740786). Results pinned to fb62a6c; see [implementation status](docs/IMPLEMENTATION_STATUS.md) for limitations and outstanding work.

G05 now includes bounded archived conversation, topic recall, independent character reactions, virtual diagnostics, progressive investigation hints and authored silence timing. The real-model native Linux smoke has passed; full quality acceptance remains open. See [G05 status](docs/G05_IMPLEMENTATION.md).

Design commitments: failure teaches without undoing meaningful choices; sources and their consequences persist; multiple independent evidence routes support player-led deduction; the OS responds diegetically to fictional tension. The first three hours, character restraint and workstation sound are launch quality priorities, not yet accepted features.

G05 v0.7.2 tranche: persistent source withdrawal from explicit confirmed training consultation termination, queued reaction cancellation, offer cancellation without erasing debt or prior records, and known-only WHAXON coverage debrief. Source state survives case transition and transcript reset; training records remain independently sufficient. Campaign-specific betrayal/burn events and recovery branches remain G06–G08. Existing signed reports unchanged. CI pending.

G05 atmospheric foundation: deterministic ordinary/elevated/critical/aftermath projection from training assessment state, text status, optional subtle accents, original locally synthesized ambience and bounded transmission/activity/seal/recovery cues. Master sound, separate persisted ambience/effects/voice levels (voice reserved for authored recordings), reduced motion and atmosphere opt-out. No actual machine sensing, microphone or network audio. Campaign heat mapping and production voice assets remain downstream. CI pending.

Final disclosure/audio regression tranche: common obfuscated canon names and indirect disclosure probes route to authored boundaries; tests cover fresh, partially discovered and restored training states, ordinary adjacent topics, rejected generated text and unchanged authoritative state. Audio regression uses a simulated WebAudio context to verify cooldown, mute, state projection and accessibility override; human listening and campaign-specific reveal-state tests remain downstream. No finite lexical test proves zero leakage. CI pending.

## G06 first playable implementation slice
Monaco VIOLETTA formal briefing, explicit acceptance, scoped fictional records, two independently corroborated routes (social register/courier or forensic access/chronology), persistent mission status, four document decisions, a 45-minute active-time budget and one evidence-preserving delayed-viewing recovery window. GUI WHAXON and terminal share typed mission actions. Campaign transition is implemented in this working branch; exact visual acceptance and external human playtests remain open. G05 human quality and final model approval are deferred to G09; automated regressions remain required.

G06 counterintelligence tranche: explicit fictional host connection attempts enforce authorized scope; denied connections persist heat exactly once per unique action receipt, never expose records. Three denied attempts close the viewing window; one evidence-preserving recovery opportunity resets current heat but retains cumulative violations. Outcome-specific terminal reactions and formal debrief correspondence are authored. Terminal and native WHAXON share the same reducer. Campaign tension drives accessible workstation presentation. CI pending.

G06 narrative/native tranche: Marlowe now answers explicit objective, authorization, metadata, decision and interruption questions using observed evidence and mission state; the local model receives no operational context. NIGHTINGALE is discussable only after its archive record is read, and later identity remains undisclosed. Decision preview displays exact filename, recipient and comparison/provenance status without predicting the outcome. Added native smoke through actual WHAXON controls and formal mail, including a complete forensic route. CI pending. Previous heat tranche Foundation 48968143215 and native 48968143164 passed; final G05 hybrid 48966391507 passed.

G06 campaign continuity tranche: explicit archival of completed/failed Monaco operations creates a distinct immutable closure record, not a falsely complete signed evidence report. Observed original bytes, independent provenance, existing seals, player hypotheses/links, outcome and cumulative heat/recovery history are retained under the existing archive manifest. Unobserved records are excluded; archived artifacts remain readable and eligible for later composite proofs. After archival, optional training can resume without resetting the campaign outcome. `mission archive confirm` and native Archive operation control; G07 successor contracts remain to be implemented. Earlier native Monaco smoke 48968702267 and Foundation 48968702293 passed. New regression CI pending.

## Functional Monaco desktop tranche
Implemented atomic five-window Monaco workspace arrangement (explicitly requested, resolution-scaled, persisted via existing window state), original locally authored vector harbor wallpaper, panel and functional desktop shortcuts, detailed File Manager listings and navigation, split mail reading pane, simulated resource meters, GTK-like styling and native preset smoke coverage. The approved original PNG remains unchanged. The new vector wallpaper is an interim original asset, not the approved photographic wallpaper; the reference image was not used as a flattened interactive screen. Exact visual fidelity and owner screenshot approval remain outstanding. CI pending.

G06 diegetic gameplay refinement: supplemental operational mail, live contract countdown and status transitions, explicit known-only progress projection, mission-specific progressive hints that distinguish generic report coverage from sufficient provenance, and read-only native controls after setbacks/completion. Delivery buttons require observed selected records. Historical evidence bytes remain unchanged for compatibility. Desktop tranche Foundation 48970011402 and native 48970011454 passed; full hybrid 48968702333 passed. New tranche CI pending. External playtest, exact photographic wallpaper and screenshot acceptance remain open.

G06 entry and acceptance tranche: explicit Start campaign action and contract file, formal revised viewing terms after scope/deadline setbacks, known-only working assessment distinct from training certification, regression tests. Playtest protocol in docs/G06_PLAYTEST.md. Engineering CI pending; independent playtest and owner visual approval remain mandatory and are not represented as passed.

## G06 engineering acceptance candidate
Foundation 48970678424 and native 48970678434 passed on 00efaa6. Final tranche reserves mailbox capacity across player send and world correspondence, restores canonical Monaco outcome rule (both versions read → handed-real; only original read → gambled; independent corroboration remains separate quality measure), preserves legacy archive outcomes, and removes training scoring controls from Monaco working assessments. Added regression tests. Final candidate CI pending. G06 is not fully closed: exact approved photographic composition and independent five-person first-ten-minute/three-hour acceptance remain unverified. No human ratings or visual signoff fabricated; see G06_PLAYTEST.md. G07 scaling remains subject to those acceptance requirements or explicit owner deferral.
