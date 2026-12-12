# CYPHER

Offline espionage game inside a realistic Kali/Xfce-inspired fictional operating system. Explore a fictional internet, investigate documents, use simulated WHAXON and uncover The Bureau's betrayal.

[Master roadmap](ROADMAP) · [Approved visual contract](docs/UI_REFERENCE.md) · [Original mission specification](docs/archive/roadmap-v0.2.1.md)

Development: virtual workstation and native applications implemented; G01–G03 launch engineering accepted. Wails selected for desktop runtime. No playable campaign yet.

## Approved desktop design

![CYPHER OS — approved Monaco workstation](docs/design/cypher_os_monaco_intelligence_workstation.png)

## Technical foundations

[Architecture](docs/ARCHITECTURE.md) · [Game rules](docs/GAME_RULES.md) · [Gate ledger](docs/GATES.md) · [Desktop interaction proof](prototype/desktop/README.md). See [workstation milestone](docs/WORKSTATION_MILESTONE.md) for running the headless engine and native candidate. See [G01 acceptance](docs/G01_ACCEPTANCE.md) and [rights policy](docs/LICENSING.md) for foundation evidence and remaining G10 distribution clearance.

Native dependencies are pinned in `native/go.mod` and `native/go.sum`; CI records dependency and binary evidence. Use the root Go module for headless tests and the native module for the platform build.

[Project rights notice](RIGHTS.md) · [Distribution clearance checklist](docs/LICENSING.md).
