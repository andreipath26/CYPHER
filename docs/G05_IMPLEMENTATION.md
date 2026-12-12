# G05 implementation status — world and dialogue

The stock OS now supports separate Marlowe terminal dialogue and Secure Messenger for three independent fictional contacts. The restricted embedded XML pack has 57 original categories, exact/wildcard priority, bounded context matching, redirects, lexical topic fallback and seeded reply selection. This is a deliberately restricted AIML-inspired grammar, not full AIML. No external ALICE corpus. Explicit non-sensitive preferences, recent dialogue, event sequence and relationship metrics are profile-local. Clear removes social memories and recent history, not professional relationship state or exported copies. Retention: recent 200 exchanges, 32 proactive events, five preference keys; 80 messages per other contact. No lifetime turn quota. No disk-segment transcript yet. Rule-only quality and naturalness not accepted.

World simulation uses active virtual time. Independent contacts can go temporarily away; messages queue and deliver deterministically when available. Scoped source consultation requires an observed authored source and explicit consent; consultation remains interpretation, not a finding or authority. Optional Ruiz administrative consultation costs 50 fictional credits; no access expansion or actual bribery. Ledger, favors, expiry and debt persist. Scheduled formal Bureau reference mail and immutable attachment can be read/saved into virtual Downloads; bulletin and operations calendar update from world events. No campaign assignments or secret disclosures have been implemented. Marlowe's event reactions to successful seals/submission use typed game events, never generated commands. Proactive social mute remains independent from formal notices.

Native smoke extends G01–G04 coverage through memory capture, Vance/Shaw conversation, Ruiz offer and settlement, scheduled mail/attachment, operations ledger and bulletin. Foundation covers parser rejection, replay, memory correction/deletion, 1000-turn bounded soak, scoped consultation, contact queues, favor confirmation and dynamic page. Native integration CI passed on all three platforms.

Remaining G05 requirements: genuine offline neural model comparison and production inference integration if required; human-reviewed 100-prompt/multi-dialogue evaluation; broader original persona content and natural follow-up depth; segmented transcripts and episodic retrieval; authored voice, streaming/cancellation and interruption behavior; story-critical disclosure/silence/relationship arcs (actual campaign instances downstream); remaining world content, attachment handling and human quality testing. Do not close G05 on passing engineering smoke alone.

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

These are synthetic CI observations, not end-user hardware guarantees or human quality scores. The neural comparison comprises 110 isolated non-boundary prompts plus ten live multi-turn turns. Zero generation errors is not a factual-accuracy or spoiler-safety guarantee. The desktop currently uses authored rules; no neural runtime is bundled or integrated. G05 remains OPEN for production hybrid integration, sustained human quality, full hybrid continuity comparison, memory, voice and remaining character/world acceptance.

## Hybrid integration pass 1
Trusted Go dialogue planning and commit, bounded social context projection, one cancellable asynchronous bridge job, stale-context rejection, authored fallback and generated-turn accounting added. Adapter tests added; no native model process is connected yet. CI pending.
