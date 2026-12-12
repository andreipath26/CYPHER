# CYPHER add-on ecosystem

Approved extensibility architecture from foundation; player-facing manager and first-party reference packs before v1.0 release; community authoring SDK and distribution can evolve after release. Preserve the approved stock desktop and canonical Marlowe/campaign.

## Package format and types
Proposed .cypherpack is a ZIP archive with versioned manifest.json, namespaced package ID, semantic version, author, license, description, minimum/maximum supported engine API, dependencies/conflicts, content declarations, permissions, hashes and optional publisher signature. No arbitrary installers. Types: themes/skins (validated design tokens, icons, wallpapers, sounds and bounded style declarations); missions/campaigns (validated graph and artifacts); handler packs (original persona, AIML, allowed memory and knowledge projection, optional reviewed local model assets); tools/apps (declarative UI and typed simulation API); world extensions (sites, organizations, NPCs, events, services); localization/audio and simulated hardware packs. Multiple types per package. New handler is selectable in a separate compatible campaign/profile; cannot replace canonical Marlowe in stock storyline without an explicitly identified modded campaign. Handler live chat retains terminal convention.

## Native Software Manager
Separate real game-content installation from fictional apt package operations; both use coherent OS styling. Local import, inspect manifest, publisher/source/license, requested capabilities, preview themes, validate dependencies/API versions, install/enable/disable/update/uninstall, backup, rollback and repair. Transactional staging and atomic registry replacement; no mutation on invalid package. Default offline; no required online marketplace or account. Optional community repository/store is future opt-in proposal only. No automatic external downloads.

## Trust boundaries
Never run native executables, shell scripts, arbitrary JavaScript or host file/network commands from add-ons. Declarative app rendering via approved components and capability-scoped typed engine actions. Future sandboxed scripting requires separate threat model, strict limits and approval. Validate archive entry paths, reject traversal, symlinks, duplicate names, absolute paths, invalid manifests, unbounded decompression and excessive resource use. Verify digests; signatures establish publisher authenticity only with trusted key, not package safety. Explicit consent for capabilities, safe local assets, no external resource fetch, no privileged webview API. Strict namespace boundaries, dependency cycle/conflict detection, deterministic event ordering, scoped permissions. Narrative facts not writable by dialogue. User-authored handlers use restricted AIML and same memory/spoiler boundaries; local models must be supported safe formats, no arbitrary code loaders. Never treat downloaded content as trusted system instructions.

## Saves and compatibility
Pin package IDs/versions/digests in each modded save. Canonical and modded profiles isolated; independent handler memories; explicit migration with backup. Detect absent/incompatible dependencies on load, offer restoration or safe read-only/export; no silent corrupting removal. Themes may be applied independently without rewriting campaign state. Base game fully playable offline without third-party packages. Preserve stock assets, recovery mode and default theme. Public API versioned, deprecation and migration documented.

## Creator tooling and acceptance
G02: extension registry, namespaces, save manifest and capability interfaces. G03: Software Manager, declarative app and theme extension points. G05: mission/world/handler pack contracts and local dialogue integration. G08: reference campaign, fictional app/tool, skin and alternate handler examples; validate content graph and separate save. G09: import/install/update/rollback/remove tests; malformed/hostile archives, dependency cycles, incompatible versions, resource limits, save isolation, no real network/process escape, all supported pack types and base-game recovery. G10: publish format documentation, validation CLI, examples, compatibility policy, rights and redistribution notices. Post-v1: optional visual creator, community sharing and curated repositories after approval. No claim of implementation before tests.

## Native creator tools and SDK
Development Studio, Mission Creator and Handler Studio provide local declarative authoring, validation, preview, isolated headless tests and package export. Ship functional tools with the v1.0 SDK; future advanced visual editing and curated repositories remain optional expansions. Require permission checks, no executable extensions, bounded content, versioned schemas, stable examples and modded save isolation. New universes can reuse OS/World/Intelligence/SDK logical interfaces without changing stock canon. See PLATFORM_SANDBOX.md.

## Edition and perspective compatibility
Support edition metadata, period-specific fictional technology/app catalogs, skins, alternate perspectives and handler/world/campaign packs with pinned dependencies and isolated saves. Reference era pack validates compatibility before v1.0; complete 1995/2005/2040 campaigns are future expansions. No arbitrary executable plugins. See DEEP_SIMULATION.md.

Initial implementation: see [G03 local theme packages](G03_PACKAGES.md). Other pack types and dependency resolution remain planned.


## Current implementation boundary
G05 does not add new pack types: local theme package lifecycle remains the implemented G03 subset. Handler, mission, application and world pack import are not yet enabled. [Status](IMPLEMENTATION_STATUS.md).

## G08 reference authoring examples

`examples/reference-addons/` contains four source-form reference packages: a standalone campaign graph, a declarative fictional dossier app, a token-only skin, and a restricted alternate-handler profile. Each manifest pins the SHA-256 digest of every included content file. The examples use fictional records, local typed action names, local color tokens and authored dialogue data. They contain no executable payloads, remote assets, or publisher signatures.

These folders are authoring examples, **not importable `.cypherpack` archives**. The current importer accepts only the two-file theme package in [G03_PACKAGES.md](G03_PACKAGES.md); it does not install campaigns, apps/tools, or handlers. The campaign and handler examples are explicitly scoped to a modded profile and do not replace stock campaign truth or Marlowe. `internal/persistence/reference_addons_test.go` checks manifest hashes, campaign graph references, independent evidence routes, declarative app actions, token-only skin values, handler knowledge boundaries, and persistence isolation of an installed sample skin from the stock save. This verifies the examples and current theme-profile isolation; it does not claim that the other pack types are supported by the runtime.
