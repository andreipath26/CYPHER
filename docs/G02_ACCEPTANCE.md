# G02 — virtual workstation acceptance matrix

Scope: v0.7.1 launch roadmap. This ledger distinguishes implemented behavior, automated evidence and future release work; it does not mark a gate passed without successful results on a pinned commit.

| Requirement | Implementation / evidence |
|---|---|
| Deterministic serialized state | Revision check, idempotency, bounded event scheduler, transactional save callback, concurrency/replay tests |
| Virtual Linux filesystem | Read/list/create/write/move/copy, permission and group checks, protected roots, trash/restore/purge, local-only virtual paths |
| Virtual identity and volume | Operative/root and bureau group semantics, authored identity files, simulated vault lock/unlock, replay redaction and trash isolation |
| Session and services | Boot/login/logout/lock/unlock/restart/shutdown, virtual processes, bounded log, active-time scheduler and resource accounting |
| Persistence | Strict canonical JSON, exact duplicate-key rejection, checksummed envelope, v1→v2 migration, atomic replacement, previous valid backup, damaged original preservation, native recovery screen |
| Profiles | Constrained names, per-profile saves, platform-held single-instance lock, switch only from login/off, queued action isolation, profile integration test |
| Desktop | Real native Wails shell, application search, places/system menus, taskbar, four workspaces, move/resize/maximize/restore/minimize/focus, keyboard shortcuts, context menu, screen clamping, settings, notifications |
| Extension foundation | Profile-pinned engine-authored declarative reference extension, namespace and capability/version/digest validation; external package lifecycle G03 |
| Acceptance | Foundation tests/vet/race/syntax and native build + DOM interaction smoke; latest workflow result must be recorded before closure |

Native smoke exercises engine bridge, virtual file write/read, window launch, minimize/taskbar restore, workspace isolation, maximize/restore, lock/unlock, launcher filtering, profile creation/switch, persistence reload and cross-profile non-disclosure. Foundation includes negative tests for protected paths, stale and duplicate actions, tampering, malformed saves, lock conflicts, migration and profile separation.

Known boundaries: simulated volume permission gate is not cryptographic protection of host saves. OS lock is per profile directory. No real shell/network/host file access from virtual actions. The stock desktop is a functional early implementation; exact approved Monaco screenshot match and owner visual review remain G06, full accessibility/usability/performance evaluation G09. Complete package import is G03; campaign, cross-contract simulation, nested virtual guests and deep world are later scoped milestones under the approved thriller-first roadmap.

Earlier evidence: 2a19586 — Foundation 48919837754 and native 48919837760 passed (Linux DOM smoke, all three platform builds). a93981f — Foundation 48920007470 and native 48920007451 passed (cross-platform lock and group changes). The final expanded smoke and recovery changes require their own passing runs.

## Accepted launch-scope engineering evidence
2026-12-12 — implementation commit `1ec3136252c917e3312826c7640b1ee4aa4a8695`. Foundation [48920398203](https://github.com/andreipath26/CYPHER/actions/runs/48920398203) PASS; Native runtime [48920398204](https://github.com/andreipath26/CYPHER/actions/runs/48920398204) PASS. Both workflows passed on Linux, Windows and macOS; native smoke exercised actual webview interaction, profile switching and persistent file recovery. Reviewer: automated CI, results inspected by ChatGPT. G02 launch-scope engineering gate closed. This is not a claim of final artwork, full human usability acceptance, release licensing, or expanded post-launch systems. G01 and G03–G10 remain independently open.
