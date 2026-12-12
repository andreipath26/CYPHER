# Current implementation status

| Gate | State | Evidence |
|---|---|---|
| G01 Foundation | Closed, launch engineering | [Acceptance](G01_ACCEPTANCE.md) |
| G02 Operating system | Closed, launch engineering | [Acceptance](G02_ACCEPTANCE.md) |
| G03 Native applications | Closed, launch engineering | [Acceptance](G03_ACCEPTANCE.md) |
| G04 Intelligence | Closed, launch engineering | [Acceptance](G04_ACCEPTANCE.md) |
| G05 World and characters | In progress; source-interview and locale-persistence refinements passed Foundation/native CI at `e7135ca`; current code adds bounded counter-evidence interviews and English fallback; human quality, dedicated manual hybrid/model acceptance, and production model acceptance remain open | [Implementation](G05_IMPLEMENTATION.md), [evaluation](MARLOWE_EVALUATION.md) |
| G06 Monaco and campaign entry | Engineering checks pass on the integrated branch; visual and external playtest acceptance remain open | [Campaign](CAMPAIGN.md), [G06 playtest protocol](G06_PLAYTEST.md) |
| G07 selected story | Selected engineering passed at `8d6b201`; current candidate at `0bc3b40` passed Foundation 49006551127 and native runtime 49006551086 on all three platforms | [Campaign](CAMPAIGN.md) |
| G08 selected story and endings | Selected story and ending paths passed at `8d6b201`; validator, retry-continuity and UI refinements passed at `0bc3b40` (Foundation 49006551127; native runtime 49006551086) | [Campaign](CAMPAIGN.md), [Add-ons](ADDONS.md) |
| G09 Quality | Pending | [Gate ledger](GATES.md) |
| G10 Distribution | Earlier intermediate amd64 package is public; final playtest package awaits manual workflow dispatch after G05 model/hybrid runs; rights and clean-machine acceptance remain open | [Rights](LICENSING.md), [Kali package](KALI_PACKAGE.md) |

Authored campaign callbacks, the bounded read-only reference add-on validator and source-folder packer, the profile-persistent CLI notebook, already-observed source citations, and source-aware contact follow-ups passed Foundation [49001020265](https://github.com/andreipath26/CYPHER/actions/runs/49001020265) and native runtime [49001020496](https://github.com/andreipath26/CYPHER/actions/runs/49001020496) at `03ae667`. The native WHAXON notebook panel passed Foundation [49001621116](https://github.com/andreipath26/CYPHER/actions/runs/49001621116) and native runtime [49001621138](https://github.com/andreipath26/CYPHER/actions/runs/49001621138) at `7ee6d9e`. Final code candidate `0bc3b40` adds five partial locale catalogs and truthful fallback, stricter capability and cross-platform path/mode/schema checks, bounded directory traversal and JSON parsing, retry-safe campaign callbacks, up to 128 archived attempts within a 4 MiB archive ceiling, and persistent status announcements for assistive technology. Foundation [49006551127](https://github.com/andreipath26/CYPHER/actions/runs/49006551127) and native runtime [49006551086](https://github.com/andreipath26/CYPHER/actions/runs/49006551086) passed on all three platforms. Non-theme runtime imports remain unsupported; evidence authority is unchanged.

Current G07/G08 evidence is pinned to commit `8d6b201`: [Foundation 48979986340](https://github.com/andreipath26/CYPHER/actions/runs/48979986340) and [native runtime 48979986218](https://github.com/andreipath26/CYPHER/actions/runs/48979986218), all three platforms. The historical tranche notes below retain status at the time they were written; their older `CI pending` statements are superseded by this current evidence where applicable.

The selected launch catalog targets 14 main and 6 optional missions; the full 30+25 catalog remains planned. This branch implements the 14 selected main operations and 6 selected optional operations, along with campaign progression, optional unlocks, evidence-gated choices, recoverable operation interruptions, persistent closures, contact introductions, and the three Arctic endings. The full campaign suite passed Foundation 48979986340 and native runtime 48979986218 at commit `8d6b201` on Linux, macOS and Windows. The corresponding [PR #1](https://github.com/andreipath26/CYPHER/pull/1) is open and unmerged. G06 visual review and independent human playtests remain open.

## Research-derived design update — 2026-12-12

The ten-game comparison is recorded in [GENRE_RESEARCH.md](GENRE_RESEARCH.md) and its design requirements now live in [CAMPAIGN.md](CAMPAIGN.md), [INVESTIGATIVE_EXPERIENCE.md](INVESTIGATIVE_EXPERIENCE.md), and [UI_REFERENCE.md](UI_REFERENCE.md). The design calls for satisfying local case resolution within the serialized NIGHTINGALE/Pryce arc; bounded, visible callbacks to prior decisions; efficient archive/media navigation; source-linked notes and indexes; fair, non-spoiling evidence feedback; and recap/pacing without repetitive chores. This documentation update does not claim these usability and narrative-quality requirements are implemented or human-accepted. Validate them through G06 first-hours testing and G09 acceptance. Launch remains 14 main plus 6 optional operations with existing anchor truth and endings.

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


## Documentation maintenance contract

Every implementation batch must update README when user-visible capability or status changes, ROADMAP for actual progress, GATES for commit-pinned acceptance, and the affected design, architecture, rules, usage and licensing documents. Keep implementation status, verified test evidence, experiments and planned requirements distinct. Preserve normative requirements and historical archives. Record save/contracts changes, restrictions, user steps, known failures, rights and evidence. Do not silently drop planned features or change the approved visual reference.

Hybrid adapter implementation added in two passes: trusted Go commit path and native opt-in local process/UI. Earlier benchmark evidence remains pinned to the earlier commit; final CI and actual native inference validation pending.

## Latest handler mechanics
Progress-aware hints escalate through four levels every 90 seconds of active virtual time without progress, or through explicit requests even if optional messages are muted. New source reads, validations, seals and composite proof acceptance reset the hint clock. Completed assessments suppress further hints. The authored training contradiction has a three-second virtual typing/silence beat, with ordinary chat available; the native clock checks pending silence deadlines at 250 ms intervals without forcing high-frequency ordinary save writes. Transcript records a presentation marker, not a spoken line. Campaign-specific flags and confrontation remain G07 content. Actual wall-clock timing depends on active session, UI scheduling and save latency.

## Current verification boundary
Foundation [48964760937](https://github.com/andreipath26/CYPHER/actions/runs/48964760937) and stock native [48964760970](https://github.com/andreipath26/CYPHER/actions/runs/48964760970) passed at 76e6181 on Linux, Windows and macOS. Real-model native Linux smoke [48964577831](https://github.com/andreipath26/CYPHER/actions/runs/48964577831) passed at ce8ce1a. This verifies accepted model text through the actual native desktop while a virtual file operation proceeds. Full-corpus hybrid comparison and latest handler regression remain pending; external human ratings and final production selection are not accepted yet.

## G07–G08 selected campaign engineering acceptance

Branch `codex/finish-g07-g08-campaign` adds the selected M02/M04/M05/M07/M08/M09/M10/M13/M15/M16, M18/M25/M30 and S01/S03/S06/S11/S16/S25 operations. G07 preserves the VIOLETTA decision, Tangier handler boundary and Vienna disclosure order; optional contacts and Vance's Act V record are independently source backed. G08 preserves all three Arctic evidence pairs, all three recipient outcomes and the walk's exact silence. Engine acceptance tests exercise the selected path, optional independence, the 24 combinations of four Monaco outcomes, two Tangier outcomes and three Arctic endings, save validation and end-state persistence. Four declarative reference add-on examples and a focused manifest/content-graph/profile-save isolation check are present under `examples/reference-addons/` and `internal/persistence/reference_addons_test.go`; campaign, app/tool and alternate-handler import remain unsupported by the runtime. Foundation 48979986340 and native runtime 48979986218 passed at commit `8d6b201` on Linux, macOS and Windows. This records selected engineering acceptance only; G06 visual and external playtest requirements remain open.
