# Current implementation status

| Gate | State | Evidence |
|---|---|---|
| G01 Foundation | Closed, launch engineering | [Acceptance](G01_ACCEPTANCE.md) |
| G02 Operating system | Closed, launch engineering | [Acceptance](G02_ACCEPTANCE.md) |
| G03 Native applications | Closed, launch engineering | [Acceptance](G03_ACCEPTANCE.md) |
| G04 Intelligence | Closed, launch engineering | [Acceptance](G04_ACCEPTANCE.md) |
| G05 World and characters | In progress | [Implementation](G05_IMPLEMENTATION.md), [evaluation](MARLOWE_EVALUATION.md) |
| G06–G08 Campaign | Not implemented | [Campaign](CAMPAIGN.md) |
| G09 Quality | Pending | [Gate ledger](GATES.md) |
| G10 Distribution | Pending | [Rights](LICENSING.md) |

The selected launch catalog targets 14 main and 6 optional missions; the full 30+25 catalog remains planned. Current build has two fictional training investigations, not a playable campaign. Exact Monaco design reproduction remains G06.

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

These are synthetic CI observations, not end-user hardware guarantees or human quality scores. The neural comparison comprises 110 isolated non-boundary prompts plus ten live multi-turn turns. Zero generation errors is not a factual-accuracy or spoiler-safety guarantee. The desktop currently uses authored rules; no neural runtime is bundled or integrated. G05 remains OPEN for production hybrid integration, sustained human quality, full hybrid continuity comparison, memory, voice and remaining character/world acceptance.


## Documentation maintenance contract

Every implementation batch must update README when user-visible capability or status changes, ROADMAP for actual progress, GATES for commit-pinned acceptance, and the affected design, architecture, rules, usage and licensing documents. Keep implementation status, verified test evidence, experiments and planned requirements distinct. Preserve normative requirements and historical archives. Record save/contracts changes, restrictions, user steps, known failures, rights and evidence. Do not silently drop planned features or change the approved visual reference.

Hybrid adapter implementation added in two passes: trusted Go commit path and native opt-in local process/UI. Earlier benchmark evidence remains pinned to the earlier commit; final CI and actual native inference validation pending.

## Latest handler mechanics
Progress-aware hints escalate through four levels every 90 seconds of active virtual time without progress, or through explicit requests even if optional messages are muted. New source reads, validations, seals and composite proof acceptance reset the hint clock. Completed assessments suppress further hints. The authored training contradiction has a three-second virtual typing/silence beat, with ordinary chat available; the native clock checks pending silence deadlines at 250 ms intervals without forcing high-frequency ordinary save writes. Transcript records a presentation marker, not a spoken line. Campaign-specific flags and confrontation remain G07 content. Actual wall-clock timing depends on active session, UI scheduling and save latency.

## Current verification boundary
Foundation [48964760937](https://github.com/andreipath26/CYPHER/actions/runs/48964760937) and stock native [48964760970](https://github.com/andreipath26/CYPHER/actions/runs/48964760970) passed at 76e6181 on Linux, Windows and macOS. Real-model native Linux smoke [48964577831](https://github.com/andreipath26/CYPHER/actions/runs/48964577831) passed at ce8ce1a. This verifies accepted model text through the actual native desktop while a virtual file operation proceeds. Full-corpus hybrid comparison and latest handler regression remain pending; external human ratings and final production selection are not accepted yet.
