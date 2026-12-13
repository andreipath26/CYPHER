# Initial virtual workstation milestone

> **Historical milestone record.** This document preserves the early G02 implementation notes below. Those notes are superseded where they conflict with the current accepted state in [IMPLEMENTATION_STATUS.md](IMPLEMENTATION_STATUS.md), the [gate ledger](GATES.md), and the specific G01–G04 acceptance records. Current selected-story and application status is not the early skeleton described in the first paragraphs below.
Implementation started. G01/G02 remain open. Current code delivers serialized Go state, revision validation, bounded idempotency receipts, explicit simulated clock/scheduled notices, boot/login/lock/logout/restart/shutdown, virtual files and permissions, create/write/read/list/move/trash/restore, workspace/window controls, clipboard, settings, process indicators, save backup/recovery, headless adapter, and native bridge with filtered file metadata. Native desktop has functional file manager, text editor, limited virtual terminal, settings, system monitor and system information. No host command or real network interface. Native candidate uses Wails v2.17.0 in a separate module; stock Go tests require no GUI dependencies. Exact Monaco visual match is not claimed. Current interface is a functional early workstation, not the approved final artwork.

Headless: go test ./...; go run ./cmd/cypher-headless, enter one JSON action per line (ID, Expected, Kind). Example {"ID":"1","Expected":0,"Kind":"boot"}, then {"ID":"2","Expected":1,"Kind":"login"}. Native candidate: cd native; go mod tidy; go build -tags production,desktop,webkit2_41 -o cypher . on Linux with GTK3/WebKitGTK 4.1 development libraries; use production,desktop tags on Windows/macOS. Native CI compiles all three and attempts Linux Xvfb bridge handshake. Dependency lockfile and platform distribution rights/packaging still require validation. Native smoke does not replace human desktop interaction tests.

Remaining G02: actual multi-profile UI, profile/edition/package registry, cross-contract context, nested virtual environments, richer users/groups/permissions, resource accounting, encrypted virtual volumes, background clock driver, OS lifecycle/persistence hardening (cross-process lock and platform crash durability), strict content loading and schemas/migrations, contextual menus/shortcuts, resize and focus accessibility, exact visual match, full native platform interaction evidence. The initial storage schema is separate Go workstation version 1; mission schema remains design-only. Full terminal/app functionality, world, Marlowe, campaign, add-ons and other gate requirements are not implemented. Sound setting is persistence only; no audio assets yet. No gate closes on this commit.

Hardening: exclusive file creation, recursive virtual copy, owner-only permission updates, window relocation between workspaces, bounded receipt output and locked replay protection. Initial workstation JSON schema is published separately; semantic Go validation remains authoritative. Foundation CI includes JS syntax and Linux race tests. Exact schema validation and version migration remain to be implemented.

Initial evidence: Foundation run 48916531315 passed on all three platforms (commit 5e5b67f). Native run 48916531304 built Windows and Linux; Linux Xvfb webview/Go bridge handshake passed. macOS linker failed on UTType; add UniformTypeIdentifiers framework explicitly and revalidate. Native smoke now uses a temporary isolated profile, boot/login, virtual file create/read and window launch, verifying the result through the real webview bridge. Neither native packaging nor visual/human acceptance is complete.

## Thriller-first core applications
Native candidate run 48916982522 and Foundation 48916982519 passed at 0f3ce10 (three-platform build; Linux bridge smoke). Native visual and human acceptance remain open. Added permission-checked document analysis (metadata, bounded hex, SHA-256, ordered combined hash, line comparison and name/content search), shared Go virtual command parser, terminal command history and a GUI Document Analysis application using the identical engine actions. Tests exercise parity, denial, exact-byte hashing and comparison bounds. No evidence verification, report workflow or playable mission yet; G02–G04 remain open. This tranche requires new CI verification.

Verification: commit 3716931 passed Foundation (48917917438) and Native runtime candidate (48917917513). G01/G02 remain open for full acceptance. Next engineering tranche is core evidence/findings/chain/report and graphical/terminal parity. Character additions are planning only.

## G04 training investigation tranche
Implemented local authored provenance training case, scope, idempotent findings on file reads, independent corroboration, inconclusive gap, exact-byte hash seals, chain validation, hypothesis links, report preview and explicit matching confirmation, immutable submitted report, audit and native WHAXON tabs with equivalent terminal actions. Existing saves without optional Investigation field remain valid. Fixture is not Monaco or production WHAXON; only this fixed case is supported. Board uses keyboard-accessible relation selectors, not yet drag-and-drop graph. Full mission scope/lifecycle, report rubric, generic authoring, campaign, full native UX and acceptance remain open. CI pending for this tranche.

## G02 systems completion tranche
Version 2 workstation with legacy migration, checksummed strict saves, damaged-primary preservation, profile manager and separate saves, native single-instance lock, simulated vault permissions, bounded system log, resource accounting, reference extension pinning, active-time clock driver, profile selection, keyboard move/resize and workspace shortcuts. All new code awaits CI. The vault is simulated access control, not real encryption. Full external package lifecycle belongs to G03. Nested guests and concurrent-contract simulation are expansion requirements under v0.7; exact Monaco visual acceptance G06. Native cross-platform interaction, remaining UX and acceptance evidence still required.

G02 follow-up: case-sensitive virtual paths retain exact names, replay receipts redacted at virtual lock, previous backups preserved on profile open, profile switching integration test, window clipping on resize, launcher search, notifications/clear, profile-aware UI queue, and real native DOM smoke exercising taskbar restore, workspace isolation, maximize/restore, lock/unlock. Single-instance crash recovery requires verifying no instance is running before removing the empty profiles/instance.lock directory. Full GUI polish, platform-specific human tests and remaining acceptance checks are not claimed.

G02 final hardening: platform-held instance file locks release on process termination (Linux/macOS flock, Windows LockFileEx); replacement uses MoveFileExW with write-through on Windows and rename on Unix. Virtual identities and group permissions, chgrp, id, GUI group selector, pointer focus without destroying input, terminal shortcut and regression tests added. Native CI and acceptance remain required; no host permission changes or actual encryption. Legacy empty instance.lock is no longer used.

Recovery hardening: canonical required-field validation for saves, old identity-file hydration, locked-volume trash isolation, native recovery-only screen if default profile cannot load, explicit profile choice with preserved originals, recovered-backup status. Native smoke now requested on Windows/macOS as well as Linux. CI pending.

G02 acceptance: see G02_ACCEPTANCE.md. Extended smoke validates launcher and profile switching/reopen in the real webview. Final gate evidence must be pinned; no automatic closure based on documentation.

## Accepted launch-scope engineering evidence
2026-12-12 — implementation commit `1ec3136252c917e3312826c7640b1ee4aa4a8695`. Foundation [48920398203](https://github.com/andreipath26/CYPHER/actions/runs/48920398203) PASS; Native runtime [48920398204](https://github.com/andreipath26/CYPHER/actions/runs/48920398204) PASS. Both workflows passed on Linux, Windows and macOS; native smoke exercised actual webview interaction, profile switching and persistent file recovery. Reviewer: automated CI, results inspected by ChatGPT. G02 launch-scope engineering gate closed. This is not a claim of final artwork, full human usability acceptance, release licensing, or expanded post-launch systems. G01 and G03–G10 remain independently open.

G03 tranche A: functional offline browser with fixed local site registry, history and bookmarks; local Secure Mail drafts/read/archive/confirmed simulated send; validated PNG/JPEG photo viewer, terminal completion and scrollback search, dedicated Marlowe terminal chat with bounded persistent authored preview. No full G05 dialogue or mission content. Existing v2 saves hydrate optional application state. CI pending. Package lifecycle remains next.

G03 tranche B: local .cypherpack theme inspection/install/activate/disable/update/rollback/remove, strict bounded ZIP and JSON validation, explicit consent and exact digest, per-profile persistence, software manager and stock restoration. Other pack types and dependency resolution remain planned. CI pending.

G03 tranche C: read-only document viewer and filter, file associations and directory filtering, expanded virtual utilities/manual pages, reference theme archive, and native smoke for document/photo/mail/browser/terminal/Marlowe/Software Manager. Earlier tranche A passed Foundation 48920900486 and native 48920900493. Final G03 acceptance awaits new CI.

G03 CLOSED (launch-scope engineering). Foundation 48921295615 and Native runtime 48921295702 passed on implementation 9222db70f85f83465ab864664b2efa5d03a774ac. See [G03_ACCEPTANCE.md](G03_ACCEPTANCE.md) for tested scope and outstanding downstream requirements.

G01 update: Wails selected, native execution proven on all three targets (48921519292); Foundation 48921519307 passed. Dependency inventory/lock evidence added to CI. See G01_ACCEPTANCE.md and LICENSING.md for remaining rights approval.

G01 lockfiles captured from CI, committed without manually reconstructing checksums. Native build now uses go build -mod=readonly and verifies that lockfiles do not change. Historical go mod tidy instructions apply only to deliberate dependency updates.

## Final G01 launch-foundation acceptance — 2026-12-12
Implementation commit `5dc090b464195a0033dfa679868af0012dfa464e`: [Foundation 48927320054](https://github.com/andreipath26/CYPHER/actions/runs/48927320054) PASS; [Native runtime 48927320065](https://github.com/andreipath26/CYPHER/actions/runs/48927320065) PASS. Linux, Windows and macOS locked builds and native smoke passed. Dependency inventory, checksums and retained notices are established. The development rights policy is proprietary-by-default, no new public license grant; the instruction to finish G01 is interpreted as authorization to retain that conservative policy, not approval of any final EULA or grant of third-party rights. G01 CLOSED for launch foundation; final commercial distribution terms, SDK licensing, asset clearance and complete shipping notices are explicit G10 blockers. No change to G06/G09 acceptance or expansion commitments.

G04 generic case tranche: versioned authored definitions, validated hosts/sources/independence, second non-campaign composite proof fixture, refuted verdict, report rubric, network/index/timeline actions, archive and scope isolation. CI pending. GUI integration follows.

G04 UI/media tranche: scope and clickable authorized host graph/list, indexed records, evidence cards with drag/drop and accessible relation selectors, proof generator/verifier, archive, report export, six-dimension rubric and timeline. Synthetic training image and PCM audio with transcripts and timestamp annotations; real story media deferred to content milestones. All state changes are shared Go actions. CI pending.

G04 final integration tranche: strict authoring decoder/schema, independent source constraints, source citation in new case reports, proof artifact selectors, case UI cache isolation and native smoke covering network scope, findings/sealing, board, proof, image/audio annotations, report preview and terminal submission. Final CI pending.

G04 archive hardening: retain read artifacts and seal records, validate canonical archived bytes, independent cross-archive proof, scoped archive read UI/CLI and no full observation from truncated head/tail. CI pending.

G04 CLOSED (launch-scope engineering). Foundation 48944691852 and Native runtime 48944691805 passed on b785ef4ce051bfb6dea37710f6a4c27fa9c329ee. Scope: generic cases, chain, proof, archive, media, report rubric and native UI/CLI smoke. Actual story content and advanced E04 tools remain downstream.

G05 tranche A: original restricted XML rule compiler, bounded wildcard/context matching, redirects, lexical topic fallback, seeded variation, five opt-in non-sensitive preference categories, conversation continuity, proactive events, clear/export and 1000-turn automated soak. Rules-only prototype; no local model, human dialogue evaluation, full AIML compatibility or G05 acceptance claimed. CI pending.

G05 tranche B: deterministic independent contacts (Vance, Shaw, Ruiz), availability and queued messages, consented scoped-source consultations, fictional favors and credit ledger, scheduled formal mail with immutable reference attachment, dynamic bulletin and calendar, investigation event-driven handler respect. No contact dialogue changes scope or validates findings. No campaign secrets or actual operations authored. CI pending.

G05 tranche C: native Secure Messenger and Operations Calendar, Marlowe conversation/memory settings, attachment controls, terminal access, world UI smoke; clear retains professional relationship and proactive preference. G05 remains OPEN for sustained quality, hybrid runtime evaluation and remaining acceptance.

G05 tranche D: frozen synthetic dialogue corpus, deterministic rules evaluation command, pinned neural CPU candidate and dedicated evaluation workflow. This developer-only evaluation is not connected to the game. Human review and full production hybrid requirements remain open.

## Verified evidence — 2026-12-12

Implementation baseline [fb62a6c](https://github.com/andreipath26/CYPHER/commit/fb62a6c9230d2965945bb8bd001cfab0adb5731f).

- [Foundation 48961740812](https://github.com/andreipath26/CYPHER/actions/runs/48961740812): PASS, Linux/Windows/macOS.
- [Native runtime 48961740818](https://github.com/andreipath26/CYPHER/actions/runs/48961740818): PASS, Linux/Windows/macOS.
- [Offline dialogue evaluation 48961740786](https://github.com/andreipath26/CYPHER/actions/runs/48961740786): PASS on Ubuntu CI.

| Measurement | Observed |
|---|---:|
| Rules-only turns | 1,720 |
| Rules fallback turns | 266 (15.47%) |
| Distinct rules replies | 72 |
| Rules dispatch p95 | 1.554 ms |
| Neural candidate generated turns | 120 |
| Recorded generation errors | 0 |
| GGUF bytes | 491,400,032 |
| Server startup | 0.505 s |
| Peak server RSS | 652,596 KiB (~637 MiB) |
| Median first-token latency | 0.0716 s |
| Median total response | 0.949 s |

These are synthetic CI observations, not end-user hardware guarantees or human quality scores. The neural comparison comprises 110 isolated non-boundary prompts plus ten live multi-turn turns. Zero generation errors is not a factual-accuracy or spoiler-safety guarantee. Authored rules remain the desktop default; the experimental local adapter is opt-in and is not bundled as a production neural runtime. G05 remains OPEN for production model selection/integration, sustained human quality, full hybrid continuity comparison, voice and remaining character/world acceptance.

Current operation instructions: [USER_GUIDE.md](USER_GUIDE.md).
