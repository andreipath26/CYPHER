# Marlowe offline dialogue comparison (development only)

The frozen v1 corpus contains 120 isolated prompts, 20 distinct 30-turn scripted evaluation sequences and five 200-turn continuous sessions. The rules runner reopens each session halfway, records every delivered utterance, fallback, distinct response count and dispatch latency. The full hybrid evaluation over all 145 units has passed as engineering evidence; human review is still required. Existing 1000-turn automated soak remains separate. These are authored synthetic tests, not human playtests or proof of quality.

First neural candidate: official Qwen2.5-0.5B-Instruct Q4_K_M (~491 MB, Apache-2.0), model repository revision df5bf01389a39c743ab467d734bf501681e041c5, SHA-256 74a4da8c9fdbcd15bd1f6d01d621410d31c6fc00986f5eb687824e7b93d7a9db. Official llama.cpp b13171 Ubuntu x64 CPU archive, SHA-256 9dfd06783e12d2d03db426fa77497f380acea847b8b3ce1c24b9d6b11b401e9b. Both artifacts are downloaded and checked in development CI only. No weights or executable are committed, and the game does not download them. See https://huggingface.co/Qwen/Qwen2.5-0.5B-Instruct-GGUF/tree/df5bf01389a39c743ab467d734bf501681e041c5 and https://github.com/ggml-org/llama.cpp/releases/tag/b13171.

The Python evaluation harness starts a CPU-only local process with loopback binding, random API key, fixed model, one slot, 2048 context and no web UI; requests use no proxy, redirects, external tools or real player state. It records startup, file size, server peak RSS on Linux, first-token and response latency, actual output and fallback. This is a dev benchmark, not a game runtime integration, and no hard network sandbox is claimed. Sensitive fixture prompts route to authored replies before model invocation. Candidate replies are untrusted and never reach the game reducer. The first run compares isolated prompts plus a ten-turn neural conversation; the full multi-turn hybrid comparison is documented below. Human assessment remains mandatory.

Review outputs blind with 1–5 scores for character consistency, relevance, humor, continuity, variety, naturalness and factual discipline. Record reviewer, exact artifact, prompts and justification. Required median >=4/5 for consistency/relevance/continuity, zero observed unauthorized state changes or hidden-fact disclosures, no unhandled ordinary chat. These thresholds cannot be inferred from unique-reply counts or lexical routing. Compare larger candidates if 0.5B is insufficient. Production integration requires separately tested asynchronous cancellation, bounded resources, context projection, fallback and legal review. No G05 closure on this benchmark alone.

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

These are synthetic CI observations, not end-user hardware guarantees or human quality scores. The neural comparison comprises 110 isolated non-boundary prompts plus ten live multi-turn turns. Zero generation errors is not a factual-accuracy or spoiler-safety guarantee. Authored rules remain the desktop default; the experimental local adapter is opt-in and is not bundled as a production neural runtime. G05 remains OPEN for human dialogue quality, production model/voice selection, translation review and remaining character/world acceptance. The full automated hybrid continuity evaluation passed at `c98722a`.

## Experimental native local model
With a separately obtained and reviewed llama-server executable and the pinned Qwen GGUF from MARLOWE_EVALUATION.md, launch the native binary with `--dialogue-runtime /absolute/path/to/llama-server --dialogue-runtime-sha256 REVIEWED_EXECUTABLE_SHA256 --dialogue-model /absolute/path/to/model.gguf`. This is a developer option, not a game command. The launcher checks file sizes and digests, starts a loopback-only process, and falls back to authored dialogue if startup fails. Open Terminal → Marlowe for background generation, composing progress and Cancel reply. Operational topics use authored responses. The shell's one-shot marlowe command still uses authored rules. No automatic download, bundled weights, hard OS sandbox or enforced RSS ceiling. Live candidate integration and human acceptance are still to be verified; this is experimental.

## Full hybrid engineering comparison
The G05 full hybrid acceptance workflow ran all 120 isolated prompts, 20×30 and 5×200 sessions through the actual Go engine, desktop adapter and pinned llama-server on candidate `c98722a`. Five shards completed 344 turns each, reopened checksummed profile saves midway, and rejected any dialogue change to authoritative files, investigation or world. Results: 1,417 neural, 115 fallback and 188 authored turns; 1,365 distinct hybrid replies; median adapter latency 1.606 s, p95 2.317 s. Native model smoke also passed on that candidate. CI generated the [blind-review artifact](https://github.com/andreipath26/CYPHER/actions/runs/49010733347); its `human_quality` field is explicitly `NOT REVIEWED; engineering evidence only`. G05 still requires human ratings and production choices.

## Full-corpus aggregation and independent quality review
The full-corpus aggregate passed at `c98722a`; the artifact is linked above. CI rejects missing/duplicate prompts, changed corpus content and missing midpoint reloads, and records routes, repeat counts and latency. It produces `blind-review.json` (paired A/B transcripts for all 145 units), `review-scores.csv` (blank ratings), and `review-key.json` (mapping; keep separate from reviewers until scoring). Have human reviewers first check the draft corpus for coverage and fairness, then read both blinded variants per unit and enter 1–5 ratings for consistency, relevance, humor, continuity, variety, naturalness and factual discipline plus notes and reviewer ID. Use `python tools/aggregate_hybrid.py score --key review-key.json --scores completed.csv` to check completeness and medians. A score file is not proof of reviewer identity or safety. No ratings are generated by CI. G05 cannot be closed until the mandatory quality evidence and remaining production requirements are actually accepted.
