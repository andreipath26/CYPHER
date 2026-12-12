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

## Dependency lock capture
The macOS and Windows jobs from native workflow 48927111510 passed and emitted identical resolved go.mod/go.sum content. Both reported CYPHER_NATIVE_DEPENDENCY_INVENTORY_OK 112 modules; 0 without root notices. The exact captured files are now committed, including native Go 1.25 minimum and Wails v2.17.0. CI now builds with -mod=readonly, verifies downloaded modules, and fails if lock inputs change. The new locked-build workflow must pass before final engineering sign-off. The module inventory is broader than the linked binary; no claim that all collected modules ship, or that notice presence is legal clearance.

## Final G01 launch-foundation acceptance — 2026-12-12
Implementation commit `5dc090b464195a0033dfa679868af0012dfa464e`: [Foundation 48927320054](https://github.com/andreipath26/CYPHER/actions/runs/48927320054) PASS; [Native runtime 48927320065](https://github.com/andreipath26/CYPHER/actions/runs/48927320065) PASS. Linux, Windows and macOS locked builds and native smoke passed. Dependency inventory, checksums and retained notices are established. The development rights policy is proprietary-by-default, no new public license grant; the instruction to finish G01 is interpreted as authorization to retain that conservative policy, not approval of any final EULA or grant of third-party rights. G01 CLOSED for launch foundation; final commercial distribution terms, SDK licensing, asset clearance and complete shipping notices are explicit G10 blockers. No change to G06/G09 acceptance or expansion commitments.
