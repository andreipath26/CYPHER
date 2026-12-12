# Living fictional world

## Current implementation status — 2026-12-12

The selected 14+6 campaign, persistent contacts, source-bounded consultations, world events and authored disclosures are implemented. The final code candidate passed Foundation/native CI at `0bc3b40`. Historical tranche notes below keep their original wording. Broader independent NPC schedules and unselected campaign arcs remain post-launch scope; human character/dialogue quality acceptance remains open.

Approved design: CYPHER OS remains a persistent environment rather than a menu between missions. The player can browse, investigate, personalize the workstation, chat and revisit prior systems without accepting a contract.

## World simulation
- Time-versioned fictional websites and archives, public news, business activity, calendars, financial transactions, service availability, changing contact availability, company closures and competing organizational interests.
- Authored events and deterministic simulated schedules. Choices change subsequent records, news, sites, witness behavior, correspondence, access and epilogues; preserve earlier versions in accessible archives where appropriate. No mandatory discoveries destroyed by background events.
- Fictional rival agencies, journalists, private investigators, informants and organizations with their own goals; optional contacts and competing assignments. Reputation by organization and documented decisions, not a universal morality score.
- Independent investigations, optional ethical choices, source protection, redaction, rejecting questionable contracts, cold cases and returning to previously investigated systems. No forced exposition or objective markers.
- Player-controlled calendar, notifications, urgency and hint settings; never punish real-world absence. Optional time-sensitive events may expire in simulated active time only; all mandatory paths remain reachable.
- Persistent desktop personalization, searchable case archive, player-authored notebook, evidence links, alternate hypotheses and timelines. Never automatically expose an undiscovered relationship.
- Optional operational economy, fictional expenses/rewards and workstation upgrades; no real purchases, grind or mandatory paywalls. Experimental fictional utilities, diagnostic lab, changelogs and technical assistance from Marlowe, available through authored contracts and simulated package distribution.
- Preserve terminal-only live Marlowe conversation, formal mail, genuine OS behavior and exact stock visual reference. Optional additional handlers via compatible modded campaigns; no forced replacement of Marlowe.
- Post-campaign world and contracts use ending-aware clients and events, retaining canonical final choice. See CAMPAIGN.md for procedural generation.

## Implementation and acceptance
G02 persistent clock/event infrastructure and state versioning; G03 search, calendar, notebook, package manager and personalization; G05 authored organizations, websites, events, factions, economy prototypes and contact models; G06–G08 populate all seven acts with observable consequences and optional investigations; G09 verify revisit behavior, archived versions, determinism, time/suspend behavior, no softlocks, economy without grind and post-ending continuity. Content must be local, fictional and validated. No live internet, real targets or autonomous external actions.

## Operative sandbox and internet expansion
[PLATFORM_SANDBOX.md](PLATFORM_SANDBOX.md) adds fictional counterintelligence, cover identities, informants, intelligence marketplace, independent investigations, concurrent contracts, unreliable sources, dynamic opposition, faction careers and persistent favors/promises/reputation. Expand the offline internet with news, corporate sites, forums, public registries, authorized restricted networks and historical archives; hundreds of sites are a phased long-term goal. Failure/recovery, optional training, adaptive audio and ending-aware careers must preserve mandatory clue paths and the immutable ending. No real targets or external actions.

## Independent people, institutions and media
Implement character schedules, scoped knowledge, evolving careers and relationships, fictional hidden communities, software vendors, detailed operational economy, interactive fictional news, recoverable workstation incidents and interconnected procedural cases as specified in DEEP_SIMULATION.md. Persist events and authored truth across revisits and saves. No real-world services or data.

## Independent assets
Vance, Shaw and Ruiz have independent objectives, availability, relationships, provenance, knowledge, and event-driven replies. Authored field observations and scope-approved fictional access only. See INTELLIGENCE_ASSETS.md.


## Current implementation
Active-time schedule delivers formal reference mail and immutable attachment plus bulletin updates. Contact availability, queued replies, separate messages, calendar, fictional credits and optional favor expiry/settlement are implemented and covered by native smoke and engine tests. The broader persistent economy, organizations, changing websites, career and campaign-driven consequences are still planned. [Implementation](G05_IMPLEMENTATION.md).

## Investigative experience requirements
[Investigative experience and atmosphere contract](INVESTIGATIVE_EXPERIENCE.md) governs informative failure and authored recovery, persistent source consequences, independent evidence routes, diegetic learning, adaptive workstation presentation/audio, and Marlowe's disclosure restraint. These are required launch-quality refinements, not additional campaign count. Existing scope and anchor outcomes are preserved.

Consequential NPCs retain stable identities, availability, commitments and source status across mission changes, recovery, save/reopen and ending-aware exploration. Permanent burned-source outcomes do not reset; authored repair, when possible, must be explicit. Alternate independent mandatory clue routes remain viable. Exhaustive simulation remains E02; launch requires coherent source continuity.

G05 v0.7.2 tranche: persistent source withdrawal from explicit confirmed training consultation termination, queued reaction cancellation, offer cancellation without erasing debt or prior records, and known-only WHAXON coverage debrief. Source state survives case transition and transcript reset; training records remain independently sufficient. Campaign-specific betrayal/burn events and recovery branches remain G06–G08. Existing signed reports unchanged. CI pending.
