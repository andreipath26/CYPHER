# G03 — Native application launch engineering acceptance

Accepted implementation: `9222db70f85f83465ab864664b2efa5d03a774ac` (2026-12-12).
- [Foundation 48921295615](https://github.com/andreipath26/CYPHER/actions/runs/48921295615): PASS (Linux, Windows, macOS).
- [Native runtime 48921295702](https://github.com/andreipath26/CYPHER/actions/runs/48921295702): PASS (Linux, Windows, macOS). Smoke exercises actual native document viewer, sample image, mail read/draft, fictional browser/history, Marlowe interface, terminal completion, package activation and stock restoration. G02 smoke remains exercised.

| Launch-scope requirement | Implementation |
|---|---|
| File manager/editor | Virtual navigation/filter, create/read/write, group and mode, copy/move/trash/restore, editor and virtual clipboard |
| Document/photo | Read-only text viewer with search, PNG/JPEG validation and zoom, file associations |
| Search and inspection | Permission-checked shared search, metadata, hash, diff, hex |
| Terminal | Quoted command parser, completion, bounded current-session history/output search, help/manual subset, file utilities/system summaries |
| Basic add-on lifecycle | Bounded local two-file ZIP theme pack, digest preview and consent, activation, update, one-version rollback, disable/remove, profile-pinned state, stock restoration. Regression tests include malformed packages and CSS token injection. |
| Mail foundation | Local mailbox, read/search, draft, confirmed simulated send, archive; no external delivery |
| Browser foundation | Authored fixed fictional registry, local search, navigation/history/bookmarks; no external browsing |
| Marlowe chat surface | Dedicated terminal tab, limited authored dialogue fixture and bounded persistent transcript |
| Shared authority | Typed Go reducer, save transaction, profile isolation, bridge projection, all applications use same state |

Closure is limited to G03 launch-scope engineering. Full conversational intelligence, dynamic fictional world, mail attachments and story correspondence, source interviews, mission content and advanced add-on types remain downstream. Full human usability/accessibility, visual reference fidelity, licensing and release performance remain separate gates. The external chooser path is implemented; native smoke uses a reference archive through the same parser and install pipeline rather than a real user's filesystem chooser. No claim of complete Linux emulation, unlimited conversation, or generic mod execution. No new missions implemented.
