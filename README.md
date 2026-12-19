# CYPHER

**An offline espionage thriller experienced through an intelligence workstation.** Investigate conflicting records, follow human sources, uncover the Bureau's secrets and decide what to do with the truth. The Kali/Xfce-inspired fictional desktop is the interface, not a prerequisite for Linux expertise.

[Roadmap](ROADMAP) · [Release strategy](docs/RELEASE_STRATEGY.md) · [Current implementation status](docs/IMPLEMENTATION_STATUS.md) · [Gate ledger](docs/GATES.md) · [Usage guide](docs/USER_GUIDE.md) · [Localization plan](docs/LOCALIZATION.md)

## Gameplay-first redesign — engineering candidate

PR [#4](https://github.com/andreipath26/CYPHER/pull/4) is the staged Monaco rebuild, incorporating the desktop repair work from PR #3. Newly accepted Monaco contracts use an authoritative fictional relay with assigned host discovery, scan/quiet/burst collection, human interviews, time and trace trade-offs, recovery, evidence-gated reasoning, canonical choices and fictional payments. See the [player guide](docs/USER_GUIDE.md) and [rebuild baseline audit](docs/GAMEPLAY_REBUILD_AUDIT.md). The existing selected 14+6 campaign canon is retained; adapting its mechanics remains subsequent work after Monaco acceptance. The redesigned native screenshot and Kali-package checks have not yet produced verified artifacts; visual approval, independent playtests and release clearance remain open.

## Historical Kali playtest download (pre-redesign)

Download the [CYPHER Debian package artifact](https://github.com/andreipath26/CYPHER/actions/runs/49107634462/artifacts/16673363590). The ZIP contains `cypher-game_0.7.3~alpha1+3e44500_amd64.deb` and its SHA-256 file. This is an unreleased **pre-redesign** playtest build, not the current PR #4 candidate.

```sh
unzip cypher-game-deb-amd64.zip
sha256sum -c cypher-game_0.7.3~alpha1+3e44500_amd64.deb.sha256
sudo apt install ./cypher-game_0.7.3~alpha1+3e44500_amd64.deb
```

Package SHA-256: `a3624e30e311c7e6fb344170319a4d8c67508eadb0eb5c7dd9ba087b071b62cd`.



## Current status

Before the gameplay-first redesign, CYPHER had a native desktop and engineering coverage of the selected story campaign. The evidence below is historical; it does not attest to the current redesign candidate. G01–G04 launch-scope engineering is accepted. The selected G07/G08 campaign and follow-up callbacks passed Foundation and native runtime checks on Linux, macOS and Windows. The code candidate `0bc3b40` also passed its final three-platform checks: [Foundation 49006551127](https://github.com/andreipath26/CYPHER/actions/runs/49006551127) and [Native runtime 49006551086](https://github.com/andreipath26/CYPHER/actions/runs/49006551086). The docs sync `c330175` passed [Foundation 49007932155](https://github.com/andreipath26/CYPHER/actions/runs/49007932155) and [native runtime 49007932146](https://github.com/andreipath26/CYPHER/actions/runs/49007932146) on all three platforms. G05 real-model native smoke [49010733282](https://github.com/andreipath26/CYPHER/actions/runs/49010733282) and the 1,720-turn full hybrid evaluation [49010733347](https://github.com/andreipath26/CYPHER/actions/runs/49010733347) passed on candidate code `c98722a`. PR [#1](https://github.com/andreipath26/CYPHER/pull/1) merged into `main` as [`c5bbfd4`](https://github.com/andreipath26/CYPHER/commit/c5bbfd400bf4fea636306eb31033b4a5455f96a1) on 2026-12-13.

| Area | Current state |
|---|---|
| OS and investigation tools | Boot/login, profiles, virtual files, workspaces, WHAXON, evidence provenance, analysis, manual evidence board, proof, archive, media annotations, reports and recovery |
| Applications | Terminal, File Manager, Text Editor, dynamic System Information, source-linked notebook, document/photo viewers, Secure Mail, offline browser, Secure Messenger, Operations Calendar, and local theme manager |
| Audio | Synthesized ambience and short interface cues; mute and ambience/effects levels work. No voice-volume control is shown until voice playback exists. There is no composed soundtrack or recorded voice acting yet; production audio remains open under G09. |
| World and contacts | Marlowe terminal chat, source-aware Vance/Shaw/Ruiz follow-ups, fictional mail/news, calendar, credit ledger and optional favors |
| Selected campaign | 14 main and 6 optional operations, through the Tangier/Vienna disclosures and three Arctic endings; original 24 anchor combinations are covered by tests |
| Localization | Persisted locale preference; partial draft control labels for Simplified Chinese, Russian, Spanish, Brazilian Portuguese and German; untranslated locales are disabled; story and remaining interface copy are English pending native review |
| Add-on examples | Campaign, declarative app/tool, skin and alternate-handler references; API 1 validation and archive packaging are available, while runtime installation remains theme-only |
| Still open | G05 blind dialogue corpus, character/dialogue and translation review plus production model/voice choice; G06 visual acceptance and human playtests; G09 human product-quality acceptance; G10 rights/distribution; owner Kali install and bug hunt |

The launch selection is 14 main and 6 optional operations. The full catalog of 30 main and 25 optional operations remains planned; the unselected operations are not playable yet. The four reference add-on packs are authoring examples, not importable archives. Their manifests and source-folder packer passed cross-platform CI; only theme packages can currently be installed. See the [campaign](docs/CAMPAIGN.md), [add-on boundary](docs/ADDONS.md) and [implementation status](docs/IMPLEMENTATION_STATUS.md).

All targets, records, contacts and payments are fictional simulations. The game performs no live network scanning, actual surveillance, host shell execution or real financial transactions.

## Approved desktop design

![CYPHER OS — approved Monaco workstation](docs/design/cypher_os_monaco_intelligence_workstation.png)

This is the approved design reference, **not a screenshot of the current native build**. Exact seeded Monaco visual acceptance and independent first-three-hours playtests remain open under G06.

## Build and test

The root engine uses Go. The native Wails module has its own committed Go version and dependency checksums. Follow [workstation instructions](docs/WORKSTATION_MILESTONE.md) and the [usage guide](docs/USER_GUIDE.md). Run the core checks with:

```sh
go test ./...
go vet ./...
go test -race ./...
```

Native prerequisites and build flags are defined in the [native CI workflow](.github/workflows/native-candidate.yml). The native workflow builds and smoke-checks the desktop across Linux, Windows and macOS. The Debian package job requires passing Foundation and G05 model/hybrid checks for the exact code commit plus the full native platform matrix. The current amd64 package was built after those checks passed ([workflow 49107634462](https://github.com/andreipath26/CYPHER/actions/runs/49107634462)). Download the [historical package artifact](https://github.com/andreipath26/CYPHER/actions/runs/49107634462/artifacts/16673363590); package SHA-256: `a3624e30e311c7e6fb344170319a4d8c67508eadb0eb5c7dd9ba087b071b62cd`. See [Kali package instructions](docs/KALI_PACKAGE.md). This is not a commercial release or a grant to redistribute CYPHER; G10 rights and distribution clearance remain open.

## Marlowe and character intelligence

Marlowe's authored dialogue has 57 categories, bounded contextual matching, persistent preferences and save-backed recent/older conversation segments. An opt-in local adapter has been implemented experimentally; authored rules remain the default, production model selection and sustained human-quality acceptance remain open. No model is required to play. See [Marlowe evaluation](docs/MARLOWE_EVALUATION.md) and [G05 status](docs/G05_IMPLEMENTATION.md).

## Latest completed campaign verification

The G07/G08 campaign commit `8d6b201` passed:

- [Foundation run 48979986340](https://github.com/andreipath26/CYPHER/actions/runs/48979986340): Go tests, vet, desktop checks and Linux race tests; Linux, Windows and macOS.
- [Native runtime run 48979986218](https://github.com/andreipath26/CYPHER/actions/runs/48979986218): native builds, dependency audits and smoke checks; Linux, Windows and macOS.

These runs verify the selected campaign's engineering paths and native build/runtime checks. G05 source interview and locale-persistence foundations passed Foundation run [48990925772](https://github.com/andreipath26/CYPHER/actions/runs/48990925772) and native runtime run [48990925840](https://github.com/andreipath26/CYPHER/actions/runs/48990925840) at `e7135ca`. Native runtime run [48993783221](https://github.com/andreipath26/CYPHER/actions/runs/48993783221) built and smoke-checked an amd64 Debian playtest package at `ce470ee`; the artifact is public with the repository. Its SHA-256 is recorded in [Kali package instructions](docs/KALI_PACKAGE.md). These engineering runs do not close G06 visual or human-playtest acceptance, G05 character quality, G09 release quality or G10 distribution rights.

Follow-up engineering at `03ae667` passed Foundation [49001020265](https://github.com/andreipath26/CYPHER/actions/runs/49001020265) and native runtime [49001020496](https://github.com/andreipath26/CYPHER/actions/runs/49001020496): decision callbacks, add-on source validation and packaging, profile-persistent notes, and source-aware contact replies. The native WHAXON notebook panel passed Foundation [49001621116](https://github.com/andreipath26/CYPHER/actions/runs/49001621116) and native runtime [49001621138](https://github.com/andreipath26/CYPHER/actions/runs/49001621138). At `0bc3b40`, the candidate also rejects unsafe ZIP directory metadata and malformed compressed members. Foundation and native runtime passed on Linux, macOS and Windows. G05 native model smoke passed at `c98722a`; the full hybrid run covered 145 units and 1,720 turns, with 1,417 neural, 115 authored-fallback and 188 authored-rule replies. Median adapter latency was 1.606 s and p95 was 2.317 s. The CI marked all human-quality scores as NOT REVIEWED; the blind-review corpus is available in [run 49010733347](https://github.com/andreipath26/CYPHER/actions/runs/49010733347). The final package was produced by gated workflow [49012524492](https://github.com/andreipath26/CYPHER/actions/runs/49012524492); download it from the [artifact](https://github.com/andreipath26/CYPHER/actions/runs/49012524492/artifacts/16633537093).

## Documentation

- [Architecture](docs/ARCHITECTURE.md), [game rules](docs/GAME_RULES.md), [visual contract](docs/UI_REFERENCE.md).
- [Gate ledger](docs/GATES.md), [campaign](docs/CAMPAIGN.md), [add-ons](docs/ADDONS.md), [campaign usage](docs/USER_GUIDE.md).
- [Genre research and design transfer](docs/GENRE_RESEARCH.md), [investigative experience contract](docs/INVESTIGATIVE_EXPERIENCE.md).
- [Marlowe](docs/MARLOWE.md), [character bible](docs/MARLOWE_CHARACTER.md), [intelligence assets](docs/INTELLIGENCE_ASSETS.md), [living world](docs/LIVING_WORLD.md).
- [Rights notice](RIGHTS.md), [distribution clearance](docs/LICENSING.md), [investigation authoring](docs/G04_AUTHORING.md), [theme package format](docs/G03_PACKAGES.md).
