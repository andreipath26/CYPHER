# Monaco gameplay-first engineering candidate — verification ledger

Date: 2026-12-19. Branch: `design/gameplay-first-redesign-20261219`. PR #4 remains draft; this is **not** release or owner acceptance.

## Implemented

- Integrated the independently reviewed desktop QA fixes from PR #3 into the redesign branch without modifying main.
- Fresh Monaco contracts activate an authoritative, persistent fictional relay: scan assigned hosts to discover linked services, acquire technical records with a quiet/burst time-versus-trace tradeoff, or interview custodians for the social provenance route. Acquired records become accessible through the existing virtual filesystem and evidence tools. Direct read/copy/hash prior to acquisition is rejected.
- Use the existing mission clock, one recovery window, scope penalties, chain of custody, outcome decision and archive. Trace 100 interrupts a transfer; rotation costs viewing time. The two independent seal pairs remain canonical, as do the four decision outcomes.
- Contract payment uses the existing fictional credit ledger in the same transaction as the decision; supported delivery earns 600 credits, comparison-only delivery 300, gambled 150, decoy 100, leak 0. No real money or external target.
- Legacy accepted saves without an Operations field remain playable on the prior rules, rather than losing acquired legacy evidence. New attempts use the new relay.
- The native interface shares the same typed operations as the terminal. It selects and displays the actual briefing, presents access gates and costs, allows player-controlled discovery and retrieval, shows trace, reads correct case paths, and presents decisions and debrief.
- Restored file-manager sidebar at reference dimensions, usable application/places/system menus, semantic keyboard focus restore, appropriate disabled controls, responsive scrolling and taskbar workspace switching. Preserve the reference image and embedded separate wallpaper.
- Added deterministic engine tests, actual disk-save and legacy tests, UI regressions, and opt-in real rendered Chromium traversal of both routes through the actual restricted Go bridge. CI includes browser evidence artifacts, native screen capture and an installed-package test in an offline Kali container after package dependency installation. The existing final package gates remain in force.

## Observed local results (engineering, not human acceptance)

- Go 1.25.0: baseline and post-implementation full `go test ./...` passed, including authored campaign and endings regression tests.
- `go vet ./...`, JavaScript syntax validation, seven Node tests, and draft-2020-12 JSON schema meta-validation passed.
- Native Wails Linux amd64 executable compiled with `production,desktop,webkit2_41`. Native graphical execution locally was blocked by the environment's Unix-socket restrictions; no local Wails screenshot or installed Kali gameplay result is claimed. A local engineering preview `cypher-game_0.7.3~alpha2+monaco-preview_amd64.deb` (7,510,036 bytes, SHA-256 `eb5707152336e4934c1da3e055ab660315038f1b76152f93da1f4ef149ebc269`) was produced with the existing packaging script, using official Debian trixie shlibs metadata because the environment lacks a dpkg status database. Package extraction, matching executable bytes, executable help, checksum and ldd dependency resolution were verified, not package-manager installation or graphical play. The preview targets contemporary Debian 13/Kali runtime libraries; the gated CI package remains separate.
- The Chromium playtest exercises actual embedded desktop assets over a test-only loopback transport to the real Go Bridge and temporary persisted profile. The forensic route uses terminal input, intentionally triggers trace interruption, recovers and completes the supported operation. The social route uses WHAXON controls. Each supported delivery archives 600 earned credits and verifies the persisted campaign record. The final frozen-source test also drives decoy, leak and gamble through actual rendered controls and checks the corresponding payments and archived outcomes. All six subtests, including a compact 800×540 first-run/briefing/menu/acceptance/network scan, passed (34.322s). The compact workspace has overlapping windows and some panes require scroll/maximize; first-run focus can scroll the welcome heading above the visible area. No uncaught page errors or external browser requests were detected. This is scripted GUI interaction, not Wails or independent human playtesting.
- Screenshots at the reference size show the functional OS composition, visible briefing, active case and debrief. The approved reference is unchanged. The actual controls, data, smaller typography, system monitor, menu and mail details do not yet match it exactly. Do not imply pixel-perfect reproduction.

## Repeatable commands

From the repository root with a real Go SDK and Node installed:

```sh
go test ./...
go vet ./...
go test -race ./...
node --test internal/desktop/test/*.test.cjs
node --check internal/desktop/assets/desktop.js

# Opt-in browser test; requires installed Playwright and its Chromium
# (or CYPHER_CHROMIUM pointing to a compatible actual executable).
CYPHER_BROWSER_PLAYTEST=1 CYPHER_PLAYTEST_SCREENSHOTS=/tmp/cypher-playtest \
  go test ./internal/desktop -run '^TestDesktopMonacoBrowser$' -count=1 -v

# Native build, requires Linux GTK3 / WebKitGTK 4.1 development libraries.
(cd native && go build -mod=readonly -tags production,desktop,webkit2_41 -o cypher .)
bash tools/package_deb.sh native/cypher dist
```

## Explicitly open

- Native cross-platform CI, final Wails screenshots, clean Kali package installation/smoke and actual target-machine gameplay.
- Independent human players, owner-approved visual acceptance, 10-minute deduction and engagement/clarity targets, accessibility/audio and performance validation in a production runtime.
- Complete control inventory and all applications exercised at all supported sizes and input modes.
- Economy beyond the Monaco payment, equipment upgrades, richer relationships/contracts, and systematic conversion of the existing 14 main + 6 optional campaign missions to the new interaction model. Existing campaign code and canonical endings are preserved and domain-regression tested, not claimed mechanically redesigned or human-playtested.
- Commercial distribution/rights clearance.

Campaign expansion must wait until Monaco satisfies the specified gameplay acceptance gate. Do not merge this draft merely because automated checks pass.
