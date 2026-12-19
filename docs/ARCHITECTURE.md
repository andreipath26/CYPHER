# CYPHER OS technical design — Batch 0

Status: normative architecture with a functional native implementation of G01–G04 and partial G05. See IMPLEMENTATION_STATUS.md. The [approved screenshot](design/cypher_os_monaco_intelligence_workstation.png) is immutable: 1672×941, SHA-256 511cb93befd9c73f634da7247714c5fb2d275cf54c53a894b493f6a1c9426890. UI_REFERENCE.md and ROADMAP govern presentation.

## Runtime boundaries
Go owns domain state, persistence and all actions. The desktop uses local HTML/CSS/JavaScript embedded in a native Wails v2 webview, selected for launch engineering after actual Linux, Windows and macOS native execution and application smoke tests. This permits faithful GTK/Xfce-like chrome, document rendering, browser simulation, flexible windows and accessibility without implementing a graphics toolkit. The former standalone browser interaction prototype was removed when the native Wails shell became the only product UI. Dependency-free Node regression tests for the shipped webview code live under internal/desktop/test; there is no separate mockup desktop. Production must not require a separate browser or external server; local HTTP is not the final architecture. Native toolkit viability is accepted on commit 9222db7 and reconfirmed on f843a1b. Release packaging, clean-machine prerequisites, performance budgets and human accessibility remain G09/G10; exact Monaco visual signoff remains G06. No real external browser navigation, host shell, network or filesystem calls from player commands. Do not copy Kali branding, copyrighted game assets, or third-party source without license review.

Dependencies flow cmd -> adapters -> application -> engine -> domain. Planned packages:
- internal/domain: typed IDs, virtual paths, permissions, entities, event types.
- internal/engine: deterministic serialized reducer, action validation and snapshots.
- internal/vfs: local and remote simulated files, users, permissions, metadata, trash.
- internal/os: session, login, workspaces, desktop, clipboard, scheduler, virtual processes, resources and packages.
- internal/world: fictional sites, mail, messenger, network, organizations, news, calendar, accounts.
- internal/missions: strict YAML/JSON decoding, graph validation, lifecycle, content loader.
- internal/whaxon: scope, findings, verdicts, seals, reports and audit.
- internal/narrative: Marlowe, clues, timed events, consequences, epilogues.
- internal/persistence: atomic versioned saves, backups, migration and validation.
- internal/commands: parser, registry, virtual command dispatch.
- internal/desktop: typed GUI bridge, embedded static assets, no direct mutation in UI.
- native/: Wails desktop launcher, separate Go module; cmd/cypher-headless: implemented development adapter. Planned package boundaries describe future refactoring; current implementation consolidates core state, VFS, commands and applications in internal/engine.
- data/ for authored missions, artifacts, dialogue and world fixtures; tests/ for scripted campaigns, native smoke and screenshot comparison.

## Shared state and transactions
One authoritative WorldState; UI and CLI dispatch typed actions to same reducer. Action contains unique ID, expected revision, kind, structured payload and actor session; engine rejects stale/invalid actions and publishes ordered events after atomic commit. Snapshot projections filter unread/unauthorized content. No hidden answers in UI payload. No arbitrary command strings to OS or webview. Stable IDs independent of display text. Duplicate actions are idempotent. Persist state schema version, campaign/content version, revision, virtual files, identities, active mission, reads, findings, seals, pending decisions, budgets, flags, scheduled events, notebook/archive, economy, settings and workspace layouts. Use injected clock, deterministic ordering, bounded event queues; no sleep inside reducers. UI-only animation does not advance rules. Save in game-owned config directory via temp write, sync, atomic replacement and validated backup; offline time not charged. Corruption never overwrites last valid save.

## Security invariants
Everything in the game is fictional and offline. No OS subprocess, real package installation, scanning, DNS, HTTP or filesystem resolution from any game action. All sites resolve only against authored .example identifiers. Virtual paths normalize /, . and ..; clamp to root, never translate to real paths. Scope rejects access before mutation. Render untrusted text as text; disable external navigation, remote resources, privileged webview APIs and arbitrary HTML execution. Author assets may be embedded; no arbitrary imports. Limits for file size, event count, nested content, terminal output and save size. Release tests verify no outbound traffic or subprocesses during a full playthrough.

## Desktop acceptance
Boot/login, desktop/panel/launcher/taskbar/tray, four workspaces, window focus/z-order, move/resize/minimize/maximize/restore/close, keyboard and context menus, settings, notifications and simulated shutdown/restart. Native applications share state. Approved screenshot is seeded Monaco workspace, not a static backdrop replacing controls. Compare at reference resolution, allow responsive sizing without layout redesign; owner signs off visual match. All visible controls are implemented before release; no game HUD. Other applications and data are developed in subsequent batches.

## Data contracts
schemas/mission.schema.json and schemas/world-state.schema.json define initial structural contracts. YAML must decode to JSON-compatible values and reject duplicates, unknown fields, aliases and oversized input. Semantic rules in GAME_RULES.md supersede historical roadmap. Future schema changes require version/migration tests and documented gate evidence.

## Marlowe conversation subsystem
Add internal/dialogue for restricted AIML parsing, indexed pattern/that/topic matching, bounded template evaluation and social memory. Narrative authority projects permitted facts and selects critical responses; dialogue has no direct mutation or tool access. Terminal-only live delivery; formal mail artifacts via validated narrative events. See [Marlowe design](MARLOWE.md).

### Sustained conversation runtime
Add a separate bounded dialogue worker (in-process or isolated local runtime chosen after benchmark), persona and memory stores, streaming text events, cancellation, and lexical/semantic retrieval. Evaluate compact quantized local inference during G05. No network, tools or direct state mutation; only permitted fact projections. Persist actual generated utterances for replay. Context compaction and disk-backed transcript storage support long sessions without growing prompt/RAM without bound. Required model assets are part of offline distribution; rules-only fallback is not accepted as full-quality production mode unless it passes the sustained-dialogue gate. See MARLOWE.md.

### Technical specialist integration
Marlowe's typed event router consumes permitted discovery, error, package, completion and relationship projections. Author versioned fictional utilities, delivery events and diagnostic rules; use existing mail and package-system adapters for authorized delivery and explicit player actions. Keep the character bible versioned and separate from mutable social state. See MARLOWE_CHARACTER.md.

## Expanded campaign, extensions and world
Versioned campaign graph and completed IDs, branch flags, isolated active contract contexts, immutable main ending and independent post-campaign ledger. Authored dependencies and events compile into validated deterministic transitions. Planning catalog is not runtime content. Seeded recurring generator validates scope, clue independence and solvability. Persist world event sequence, fictional calendar, archived record versions, organizational reputation and contacts. Add versioned package registry, namespaced content, capability-scoped declarative app API, transactional local installer, package-pinned profiles and recovery. No arbitrary executable plugins or host/network access. See CAMPAIGN.md, ADDONS.md and LIVING_WORLD.md.

## Platform and sandbox architecture
Logical boundaries CYPHER OS, CYPHER World, CYPHER Intelligence and CYPHER SDK, not independent deployable services. Versioned typed APIs over common Go engine. Contract map keyed by ID/attempt with explicit UI/terminal work context, transactional event journal, deterministic timers and scoped recovery. Shared-world mutations have ownership/revision checks; retries cannot restore unrelated global snapshots. Add permission-aware local site index, faction/contact/reputation/cover profiles, fictional marketplace and financial ledger, bounded opposition and event-driven Marlowe read-only projections. Analysis tools use authored fixtures and citations; manual graph state independent of canonical truth. Nested simulated guests and declarative development/creator tools use restricted capability API, no real virtual machine or executable code. Add profile settings, training fixtures, audio scheduler and licensed embedded assets. See PLATFORM_SANDBOX.md.

## Deep simulation architecture
Add versioned NPC and relationship state, scheduled world transitions, fictional site/vendor/media registries, bounded typed interview contexts with allowed fact projections, synthetic-media player and evidence adapter, deterministic report rubric, virtual fault injection/recovery, fictional double-entry ledger and immutable seeded case snapshots with bounded validation/fallback. Extend profile persistence for virtual home and edition/perspective namespaces. Museum/declassification access is ending-aware; perspective snapshots cannot mutate main canon. Native OS system menus own saves/preferences/add-ons/commendations/credits/shutdown with accessible fallback. See DEEP_SIMULATION.md; no real surveillance, host execution or external network.


## Current G05 code boundaries
The current stock Go engine consolidates `dialogue.go` (restricted original XML rules, memory, typed proactive events), `marlowe.xml`, `world.go` (contacts, simulated schedule, attachments, ledger), `apps.go`, `cases.go` and `whaxon.go`. `internal/desktop` embeds the webview and projects state through typed actions. The native bridge strips locked/inaccessible state and attachment payloads; explicit actions read authorized content. The developer-only `cmd/dialogue-eval` and `tools/eval_marlowe.py` compare synthetic replies outside the game. The benchmark starts a pinned local model; no game action invokes a host process. Production inference integration remains open. See [status](IMPLEMENTATION_STATUS.md) and [evaluation](MARLOWE_EVALUATION.md).
