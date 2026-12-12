# v0.7.3 gate ledger
G01–G04 launch-scope engineering is closed. G05–G10 and E01–E05 remain open as release gates or post-launch expansions. Final code candidate `0bc3b40` passed Foundation [49006551127](https://github.com/andreipath26/CYPHER/actions/runs/49006551127) and native runtime [49006551086](https://github.com/andreipath26/CYPHER/actions/runs/49006551086) on Linux, macOS and Windows; the documentation sync also passed its cross-platform workflows. The selected G07/G08 campaign is engineering-complete, including all 24 original anchor combinations. Candidate `c98722a` passed G05 native model smoke [49010733282](https://github.com/andreipath26/CYPHER/actions/runs/49010733282) and full hybrid acceptance [49010733347](https://github.com/andreipath26/CYPHER/actions/runs/49010733347), covering 145 units/1,720 turns. Owner work remains: G05 blind human dialogue/translation review, dialogue/character quality and production model/voice choice; G06 visual comparison and external playtests; G09 human product-quality/usability acceptance; and G10 final distribution rights and clean-machine review. The unselected 16 main and 19 optional operations remain planned expansions. Launch scope and measurable acceptance are governed by [release strategy](RELEASE_STRATEGY.md) and [roadmap](../ROADMAP). Previous full-platform checks are preserved in [v0.6.0 ledger](archive/gates-v0.6.0.md); apply to corresponding shipped features and expansions. G07/G08 callbacks remain subject to human narrative review. G09 covers fair search/clue language, case-board and archive usability, recap/pacing review, full GUI/CLI parity, performance, accessibility, audio, saves and no critical/blocking defects. G10 covers rights and offline distribution. The [genre research note](GENRE_RESEARCH.md) informs these design checks but is not acceptance evidence.

Current selected-campaign evidence is pinned to commit `8d6b201`: [Foundation 48979986340](https://github.com/andreipath26/CYPHER/actions/runs/48979986340) and [native runtime 48979986218](https://github.com/andreipath26/CYPHER/actions/runs/48979986218), all three platforms. Older tranche notes below preserve their historical state; their pending-CI notes are not the current branch status where these later runs supersede them.

The campaign callback, read-only add-on validator, source-folder packer, CLI notebook, and source-aware contact follow-ups passed Foundation run [49001020265](https://github.com/andreipath26/CYPHER/actions/runs/49001020265) and native runtime run [49001020496](https://github.com/andreipath26/CYPHER/actions/runs/49001020496) at `03ae667`, across Linux, macOS and Windows. That Foundation run validated and packaged all four declarative reference examples; the native run succeeded without creating a Debian package. The native WHAXON notebook panel then passed Foundation [49001621116](https://github.com/andreipath26/CYPHER/actions/runs/49001621116) and native runtime [49001621138](https://github.com/andreipath26/CYPHER/actions/runs/49001621138) at `7ee6d9e`. The latest code candidate `0bc3b40` adds five partial locale catalogs and truthful fallback, hardens add-on paths/modes/schema parsing and bounded traversal, preserves the last completed decision through failed retries, allows up to 128 archived attempts within a 4 MiB ceiling, rejects unsafe ZIP directory metadata, and adds persistent screen-reader announcements. Foundation [49006551127](https://github.com/andreipath26/CYPHER/actions/runs/49006551127) and native runtime [49006551086](https://github.com/andreipath26/CYPHER/actions/runs/49006551086) passed on Linux, macOS and Windows. G06 visual/playtest, G05 dialogue/localization quality, and G10 rights decisions remain human acceptance items. The G05 native-model and full hybrid workflows now pass; the 145-unit blind corpus is awaiting human ratings.

G04/G05/G07/G08/G09: [independent intelligence assets](INTELLIGENCE_ASSETS.md), scoped source evidence, distinct persona and memory, authored disclosures, interview and relationship tests, optional refusal/debt paths and no spoilers. NZ/Spain cases post-launch. Foundation 48917917438 and native candidate 48917917513 passed for 3716931; no full gate closed.

Historical G02 systems-tranche note; its open/pending wording is superseded by the accepted G02 implementation and three-platform native/Foundation evidence below.

G02 hardening and native DOM smoke added; pass on the final commit is required. Existing WHAXON tranche passed Foundation 48919280371 and native 48919280398 at 5439a8a. Initial G02 systems Foundation 48919638378 passed at a0629bf.

G02 implementation acceptance matrix: [G02_ACCEPTANCE.md](G02_ACCEPTANCE.md). The final expanded G02 engineering evidence is recorded below; exact Monaco visual signoff remains G06 and release-wide accessibility/performance G09.

## Accepted launch-scope engineering evidence
2026-12-12 — implementation commit `1ec3136252c917e3312826c7640b1ee4aa4a8695`. Foundation [48920398203](https://github.com/andreipath26/CYPHER/actions/runs/48920398203) PASS; Native runtime [48920398204](https://github.com/andreipath26/CYPHER/actions/runs/48920398204) PASS. Both workflows passed on Linux, Windows and macOS; native smoke exercised actual webview interaction, profile switching and persistent file recovery. Reviewer: automated CI, results inspected by ChatGPT. G02 launch-scope engineering gate closed. This is not a claim of final artwork, full human usability acceptance, release licensing, or expanded post-launch systems. G01 and G03–G10 remain independently open.

G03 CLOSED (launch-scope engineering). Foundation 48921295615 and Native runtime 48921295702 passed on implementation 9222db70f85f83465ab864664b2efa5d03a774ac. See [G03_ACCEPTANCE.md](G03_ACCEPTANCE.md) for tested scope and outstanding downstream requirements.

G01: Wails selected on passing three-platform native execution and Foundation runs at f843a1b. [Foundation acceptance](G01_ACCEPTANCE.md). Dependency inventory and lock evidence added to native CI; owner licensing approval remains an explicit open requirement. No unapproved public license grant.

Historical G01 lock-capture note; its pending verification is superseded by the final locked-build Foundation/native evidence in the G01 acceptance entry below. Owner licensing approval remains an explicit G10 task.

## Final G01 launch-foundation acceptance — 2026-12-12
Implementation commit `5dc090b464195a0033dfa679868af0012dfa464e`: [Foundation 48927320054](https://github.com/andreipath26/CYPHER/actions/runs/48927320054) PASS; [Native runtime 48927320065](https://github.com/andreipath26/CYPHER/actions/runs/48927320065) PASS. Linux, Windows and macOS locked builds and native smoke passed. Dependency inventory, checksums and retained notices are established. The development rights policy is proprietary-by-default, no new public license grant; the instruction to finish G01 is interpreted as authorization to retain that conservative policy, not approval of any final EULA or grant of third-party rights. G01 CLOSED for launch foundation; final commercial distribution terms, SDK licensing, asset clearance and complete shipping notices are explicit G10 blockers. No change to G06/G09 acceptance or expansion commitments.

Historical G04 generic-case implementation note; the final G04 acceptance and commit-pinned workflows are recorded below.

G04 CLOSED (launch-scope engineering). Foundation 48944691852 and Native runtime 48944691805 passed on b785ef4ce051bfb6dea37710f6a4c27fa9c329ee. Scope: generic cases, chain, proof, archive, media, report rubric and native UI/CLI smoke. Actual story content and advanced E04 tools remain downstream.

## G05 partial engineering evidence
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

## Current verification boundary
Foundation [48964760937](https://github.com/andreipath26/CYPHER/actions/runs/48964760937) and stock native [48964760970](https://github.com/andreipath26/CYPHER/actions/runs/48964760970) passed at 76e6181 on Linux, Windows and macOS. Real-model native Linux smoke [48964577831](https://github.com/andreipath26/CYPHER/actions/runs/48964577831) passed at ce8ce1a. This verifies accepted model text through the actual native desktop while a virtual file operation proceeds. Full-corpus hybrid comparison and latest handler regression remain pending; external human ratings and final production selection are not accepted yet.

## v0.7.2 experience acceptance refinement
[INVESTIGATIVE_EXPERIENCE.md](INVESTIGATIVE_EXPERIENCE.md) adds explicit G05–G09 acceptance for known-only failure debriefs, recovery reachability, persistent consequential contacts, independently sufficient varied paths, diegetic first-three-hour teaching, adaptive accessible presentation/audio and Marlowe anti-volunteering/spoiler tests. Existing G01–G04 acceptance is unchanged. No new gate closure or human quality evidence is claimed.

Final disclosure/audio regression tranche: common obfuscated canon names and indirect disclosure probes route to authored boundaries; tests cover fresh, partially discovered and restored training states, ordinary adjacent topics, rejected generated text and unchanged authoritative state. Audio regression uses a simulated WebAudio context to verify cooldown, mute, state projection and accessibility override; human listening and campaign-specific reveal-state tests remain downstream. No finite lexical test proves zero leakage. CI pending.

## G06 first playable implementation slice
Monaco VIOLETTA formal briefing, explicit acceptance, scoped fictional records, two independently corroborated routes (social register/courier or forensic access/chronology), persistent mission status, four document decisions, a 45-minute active-time budget and one evidence-preserving delayed-viewing recovery window. GUI WHAXON and terminal share typed mission actions. This is the initial authored slice, not final Monaco content or visual acceptance. No heat mechanics, production audio, full narrative debrief, campaign transition or external playtest yet. CI pending. G05 human quality and final model approval are deferred by owner to G09; automated regressions remain required.

G06 narrative/native tranche: Marlowe now answers explicit objective, authorization, metadata, decision and interruption questions using observed evidence and mission state; the local model receives no operational context. NIGHTINGALE is discussable only after its archive record is read, and later identity remains undisclosed. Decision preview displays exact filename, recipient and comparison/provenance status without predicting the outcome. Added native smoke through actual WHAXON controls and formal mail, including a complete forensic route. CI pending. Previous heat tranche Foundation 48968143215 and native 48968143164 passed; final G05 hybrid 48966391507 passed.

G06 campaign continuity tranche: explicit archival of completed/failed Monaco operations creates a distinct immutable closure record, not a falsely complete signed evidence report. Observed original bytes, independent provenance, existing seals, player hypotheses/links, outcome and cumulative heat/recovery history are retained under the existing archive manifest. Unobserved records are excluded; archived artifacts remain readable and eligible for later composite proofs. After archival, optional training can resume without resetting the campaign outcome. `mission archive confirm` and native Archive operation control. At the time this tranche was recorded, G07 successor contracts remained unimplemented; the selected successors are now implemented and passed integrated Foundation/native CI at commit `8d6b201`. G06 visual review and external playtests remain open.

G06 diegetic gameplay refinement: supplemental operational mail, live contract countdown and status transitions, explicit known-only progress projection, mission-specific progressive hints that distinguish generic report coverage from sufficient provenance, and read-only native controls after setbacks/completion. Delivery buttons require observed selected records. Historical evidence bytes remain unchanged for compatibility. Desktop tranche Foundation 48970011402 and native 48970011454 passed; full hybrid 48968702333 passed. New tranche CI pending. External playtest, exact photographic wallpaper and screenshot acceptance remain open.

G06 entry and acceptance tranche: explicit Start campaign action and contract file, formal revised viewing terms after scope/deadline setbacks, known-only working assessment distinct from training certification, regression tests. Playtest protocol in docs/G06_PLAYTEST.md. Engineering CI pending; independent playtest and owner visual approval remain mandatory and are not represented as passed.

## G06 engineering acceptance candidate
Foundation 48970678424 and native 48970678434 passed on 00efaa6. Final tranche reserves mailbox capacity across player send and world correspondence, restores canonical Monaco outcome rule (both versions read → handed-real; only original read → gambled; independent corroboration remains separate quality measure), preserves legacy archive outcomes, and removes training scoring controls from Monaco working assessments. Added regression tests. Final candidate CI pending. G06 is not fully closed: exact approved photographic composition and independent five-person first-ten-minute/three-hour acceptance remain unverified. No human ratings or visual signoff fabricated; see G06_PLAYTEST.md. G07 scaling remains subject to those acceptance requirements or explicit owner deferral.

## G07–G08 selected campaign engineering acceptance

Branch `codex/finish-g07-g08-campaign` implements the selected 14 main and 6 optional campaign operations, ordered campaign state, operation-specific choices, independent evidence routes, optional unlock progression, recoveries, immutable operation closures, Tangier/Vienna disclosure gates, the Vance supplemental authorization disclosure, Shaw/Ruiz introductions, and the three Arctic endings. Acceptance tests include all 24 original anchor combinations and the ending-specific archive and Marlowe responses. Four source-form G08 reference add-on examples and checks for manifests, graph references, evidence independence, safe declarative content, and profile save isolation are included; campaign/app/handler import remains unsupported. Foundation 48979986340 and native runtime 48979986218 passed at commit `8d6b201` on Linux, macOS and Windows. Selected G07/G08 engineering acceptance is recorded; G06 visual review and external playtests remain open.
