# G05 implementation status — world and dialogue

## Current snapshot — 2026-12-12

Current unverified engineering follow-up: a profile-persistent player notebook with citations to sources already read in the active investigation, plus contact callbacks to previously shared source IDs. The callbacks do not repeat source contents or affect evidence authority; commit-pinned CI is pending.

G05 world and dialogue foundations are implemented; G05 remains open for production neural integration/selection, live-model validation, human quality review, authored voice/interruption behavior and remaining character/world work. A follow-up foundation patch on this branch adds source-bounded persona-specific consultation, interruptible training silence, topicless recalled-context retrieval for eligible experimental-model turns, case-insensitive native terminal routing, and the persisted locale/catalog scaffold. Foundation [48988007022](https://github.com/andreipath26/CYPHER/actions/runs/48988007022) exposed a compile error in source-aware consultation; the fix at PR head `9bca6b0` is covered by passing Foundation and native runtime workflows. The source-interview refinement at `96c3d7a` distinguishes requests for the record's context, evidentiary meaning, independent corroboration, and motive, while keeping each answer bounded to the one shared source. This refinement and the locale-persistence follow-up passed Foundation [48990925772](https://github.com/andreipath26/CYPHER/actions/runs/48990925772) and native runtime [48990925840](https://github.com/andreipath26/CYPHER/actions/runs/48990925840) at `e7135ca`, on Linux, Windows and macOS. The selected campaign adds its own G07/G08 assignments and disclosure arcs. Older tranche entries below preserve their status when written; later entries and this snapshot supersede stale pending or not-yet-implemented claims.

The stock OS supports separate Marlowe terminal dialogue and Secure Messenger for three independent fictional contacts. The restricted embedded XML pack has 57 original categories, exact/wildcard priority, bounded context matching, redirects, lexical topic fallback and seeded reply selection. This is a deliberately restricted AIML-inspired grammar, not full AIML; no external ALICE corpus is included. Explicit non-sensitive preferences, recent dialogue, event sequence and relationship metrics are profile-local. Current retention is up to 200 recent exchanges plus 16 save-backed segments of up to 32 older exchanges, a topical episode index, 32 proactive events and five preference keys; each other contact retains up to 80 messages. Segments are stored in the profile save, not a separately paged store. There is no lifetime turn quota. Rule-only quality and naturalness have not been accepted by human evaluation.

World simulation uses active virtual time. Independent contacts can go temporarily away; messages queue and deliver deterministically when available. Scoped source consultation requires an observed authored source and explicit consent; Vance, Shaw and Ruiz now give distinct interpretations bounded to that exact source’s authored observation and origin. Each reply marks its interpretation as unverified, and consultation does not change findings, seals, scope or authority. Optional Ruiz administrative consultation costs 50 fictional credits; no access expansion or actual bribery. Ledger, favors, expiry and debt persist. Scheduled formal Bureau reference mail and immutable attachment can be read/saved into virtual Downloads; bulletin and operations calendar update from world events. This base world layer does not define campaign truth; selected G07/G08 campaign cases add their own assignments and disclosure gates. Marlowe's event reactions to successful seals/submission use typed game events, never generated commands. Proactive social mute remains independent from formal notices.

Native smoke extends G01–G04 coverage through memory capture, Vance/Shaw conversation, Ruiz offer and settlement, scheduled mail/attachment, operations ledger and bulletin. Foundation covers parser rejection, replay, memory correction/deletion, 1000-turn bounded soak, scoped consultation, contact queues, favor confirmation and dynamic page. Native integration CI passed on all three platforms.

Remaining G05 requirements: production model selection/integration if required and verified live native inference; human-reviewed prompt and multi-dialogue evaluation; broader original persona content and natural follow-up depth; authored voice and interruption behavior; human quality review; and remaining world/character acceptance. Save-backed transcript segments and topical episode retrieval are implemented. The selected G07/G08 campaign contains authored disclosure and silence arcs; broader character consequences and unselected campaign arcs remain open. Do not close G05 on engineering smoke alone.

Initial offline neural evaluation implemented: pinned official Qwen 0.5B GGUF and llama.cpp CPU runner, 120 draft isolated prompts, 20x30 and 5x200 rules sessions, first live neural comparison and measured results. See MARLOWE_EVALUATION.md. No production model or quality acceptance yet.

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

These are synthetic CI observations, not end-user hardware guarantees or human quality scores. The neural comparison comprises 110 isolated non-boundary prompts plus ten live multi-turn turns. Zero generation errors is not a factual-accuracy or spoiler-safety guarantee. Authored rules remain the desktop default. An opt-in local adapter is implemented experimentally below; no model is bundled. G05 remains open for production hybrid integration, sustained human quality, full hybrid continuity comparison and remaining character/world acceptance.

## Hybrid integration pass 1
Trusted Go dialogue planning and commit, bounded social context projection, one cancellable asynchronous bridge job, stale-context rejection, authored fallback and generated-turn accounting added. Adapter tests added; no native model process is connected yet. CI pending.

## Hybrid integration pass 2
Native launcher and local streaming client, executable and model checksum checks, one generation slot, bounded replies, cancellation and composing UI implemented. Authored fallback remains default. Regression tests cover stream parsing and file validation; final CI and live native model test pending.

## Experimental native local model
With a separately obtained and reviewed llama-server executable and the pinned Qwen GGUF from MARLOWE_EVALUATION.md, launch the native binary with `--dialogue-runtime /absolute/path/to/llama-server --dialogue-runtime-sha256 REVIEWED_EXECUTABLE_SHA256 --dialogue-model /absolute/path/to/model.gguf`. This is a developer option, not a game command. The launcher checks file sizes and digests, starts a loopback-only process, and falls back to authored dialogue if startup fails. Open Terminal → Marlowe for background generation, composing progress and Cancel reply. Operational topics use authored responses. The shell's one-shot marlowe command still uses authored rules. No automatic download, bundled weights, hard OS sandbox or enforced RSS ceiling. Live candidate integration and human acceptance are still to be verified; this is experimental.

G05 continuity tranche: bounded persisted transcript segments (16 × 32 older exchanges, 169–200 recent), profile-local topical episode index with source turn numbers, explicit old-topic recall, CLI history/episodes and separate read-only segment actions. Reset clears retained segments and episodes; archived bodies excluded from native snapshot/model. Segments are embedded in the disk-backed profile save, not a separately paged store. CI pending.

## Full hybrid engineering comparison
The new G05 full hybrid acceptance workflow runs all 120 isolated prompts, 20×30 and 5×200 sessions through the actual Go engine, desktop adapter and pinned llama-server. Five independent shards each run 344 turns, compare delivered authored/rules replies, reopen checksummed profile saves midway, record routing and latency, and reject any dialogue change to authoritative files, investigation or world. Actual outputs are archived by CI. This does not substitute for external human ratings; corpus is still draft. CI pending.

Native UI now exposes older transcript segments and topical episode notes, and routes ordinary one-shot Marlowe shell dialogue through the same experimental adapter while reserved administrative commands stay deterministic. Actual Linux native-model smoke is a separate pinned-model workflow; it requires at least one accepted neural response and a successful concurrent virtual file operation. Windows/macOS stock native smoke remains separate. CI pending.

Independent contacts now react once per investigation stage to successful seals, contradictions and report completion only after a consented consultation for that attempt. Reactions are authored generic comments, not transmission of additional evidence. Away contacts queue the reaction; reset cancels it. Explicit thanks or acknowledgment of ignored advice affects limited relationship metrics. Selected campaign secrets and arcs are authored separately in G07/G08; broader campaign arcs remain gated work. Linux stock native smoke now exits as soon as the acceptance marker appears, rather than always consuming the full timeout. The `CI pending` note is the historical status of this tranche.

G05 continuity refinement: relevant older retained social exchange retrieval (one pair, bounded six-message prompt), exact prior reply recall where still retained, deterministic read-only virtual diagnostics, bounded relationship tension from explicit conversational acknowledgments, context-aware optional idle advice. No archived operational evidence enters model context; no generated state authority. CI pending.

## Full-corpus aggregation and independent quality review
CI now aggregates the five actual adapter shards, rejects missing/duplicate prompts, changed corpus content and missing midpoint reloads, and records routes, repeat counts and latency. It produces `blind-review.json` (paired A/B transcripts for all 145 units), `review-scores.csv` (blank ratings), and `review-key.json` (mapping; keep separate from reviewers until scoring). Have human reviewers first check the draft corpus for coverage and fairness, then read both blinded variants per unit and enter 1–5 ratings for consistency, relevance, humor, continuity, variety, naturalness and factual discipline plus notes and reviewer ID. Use `python tools/aggregate_hybrid.py score --key review-key.json --scores completed.csv` to check completeness and medians. A score file is not proof of reviewer identity or safety. No ratings are generated by CI. G05 cannot be closed until the mandatory quality evidence and remaining production requirements are actually accepted.

Handler mechanics tranche: separate 90-second four-tier assessment hint clock, reset on actual progress and suppressed when complete or muted. Explicit hint requests remain available. A prerequisite-gated training contradiction exercises the three-second typing/silence beat with persisted observed state; general conversation remains available during the delay. This is the training handler layer; selected Tangier confrontation and campaign disclosures are authored separately in G07/G08. The `CI pending` note is the historical status of this tranche.

## Latest handler mechanics
Progress-aware hints escalate through four levels every 90 seconds of active virtual time without progress, or through explicit requests even if optional messages are muted. New source reads, validations, seals and composite proof acceptance reset the hint clock. Completed assessments suppress further hints. The authored training contradiction has a three-second virtual typing/silence beat, with ordinary chat available; the native clock checks pending silence deadlines at 250 ms intervals without forcing high-frequency ordinary save writes. Transcript records a presentation marker, not a spoken line. Campaign-specific flags and confrontation remain G07 content. Actual wall-clock timing depends on active session, UI scheduling and save latency.

## Current verification boundary
Integrated Foundation [48979986340](https://github.com/andreipath26/CYPHER/actions/runs/48979986340) and native runtime [48979986218](https://github.com/andreipath26/CYPHER/actions/runs/48979986218) passed at `8d6b201` on Linux, Windows and macOS. Earlier real-model native Linux smoke [48964577831](https://github.com/andreipath26/CYPHER/actions/runs/48964577831) passed at ce8ce1a; it verifies accepted model text through the actual native desktop while a virtual file operation proceeds. Full-corpus hybrid comparison, external human ratings and final production model selection remain open.

G05 v0.7.2 tranche: persistent source withdrawal from explicit confirmed training consultation termination, queued reaction cancellation, offer cancellation without erasing debt or prior records, and known-only WHAXON coverage debrief. Source state survives case transition and transcript reset; training records remain independently sufficient. Campaign-specific betrayal/burn events and recovery branches remain G06–G08. Existing signed reports unchanged. CI pending.

G05 atmospheric foundation: deterministic ordinary/elevated/critical/aftermath projection from training assessment state, text status, optional subtle accents, original locally synthesized ambience and bounded transmission/activity/seal/recovery cues. Master sound, separate persisted ambience/effects/voice levels (voice reserved for authored recordings), reduced motion and atmosphere opt-out. No actual machine sensing, microphone or network audio. Campaign heat mapping and production voice assets remain downstream. CI pending.

Final disclosure/audio regression tranche: common obfuscated canon names and indirect disclosure probes route to authored boundaries; tests cover fresh, partially discovered and restored training states, ordinary adjacent topics, rejected generated text and unchanged authoritative state. Audio regression uses a simulated WebAudio context to verify cooldown, mute, state projection and accessibility override; human listening and campaign-specific reveal-state tests remain downstream. No finite lexical test proves zero leakage. CI pending.
