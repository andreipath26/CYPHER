# G01 — Foundation acceptance ledger

## Evidence accepted before the final foundation hardening
Commit f843a1bd7b03d010452580d21e8586e9ee25d5d9 (2026-12-12).
- [Foundation 48921519307](https://github.com/andreipath26/CYPHER/actions/runs/48921519307): passed on Linux, Windows and macOS. Go tests/vet, race on Linux, JavaScript syntax/model tests, schema parse and reference-image SHA-256.
- [Native runtime 48921519292](https://github.com/andreipath26/CYPHER/actions/runs/48921519292): passed on Linux, Windows and macOS; actual webview execution, typed Go actions, desktop/file/profile persistence, native application smoke.
- Approved design blob 40a1f68d2f13bb44f1630c36a248c338a575aa33 unchanged; SHA-256 checked by Foundation: 511cb93befd9c73f634da7247714c5fb2d275cf54c53a894b493f6a1c9426890.
- Selected native toolkit: Wails v2 with embedded local HTML/CSS/JS and Go reducer; no separately launched browser. Root engine module remains standard-library-only. Runtime data/schema and planned mission schema are distinct; schema parse checks do not constitute full future mission semantic validation.
- G02 and G03 already accepted; no new missions required for G01.

## Remaining checks
Native dependency inventory and lockfile capture added to CI; final commit-pinned evidence required. Verified Wails direct license retained. Owner approval of distribution model/source and asset licensing remains outstanding (see LICENSING.md). G01 engineering can be accepted independently, but the original full G01 gate must not be declared closed until its rights decision is approved. G06 visual reference reproduction and G09/G10 human/performance/distribution tests remain separate.
