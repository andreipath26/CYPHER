# CYPHER — Gameplay-first redesign, v1

Status: implementation design, not a claim that these systems already work. Supersedes desktop-first priorities for new work; preserve original canonical story outcomes and the owner-approved Monaco visual reference until a replacement is explicitly approved.

## Product thesis
CYPHER is an offline espionage operations simulator. The player operates a fictional intelligence workstation, accepts contracts, explores simulated networks, analyzes conflicting sources, manages trace/exposure, and makes consequential decisions. The operating system is the game. Every application must enable a player action, discovery, consequence, or recovery; no decorative fake controls.

## The five-minute loop
1. An in-world message offers a concrete job, fee, authorization, target, and deadline.
2. Player accepts or declines; the briefing states the objective, not the solution.
3. Player inspects the target network map, files, people, and known leads. Terminal and GUI are equally capable.
4. Player chooses a route: social intelligence, forensic analysis, or a simulated technical intrusion within authorized scope.
5. Every action produces immediate legible feedback, consumes a clear resource when appropriate, and can reveal a new lead.
6. Player builds a hypothesis, supports it with independent sources, and chooses an operational outcome.
7. Debrief shows evidence, costs, reputation, contacts, new contracts and persistent consequences.

## Player-facing systems
- **Contract desk:** jobs, clients, risk, payment, requirements, completion and declined work. One-click start; never silently accept.
- **Network console:** fully fictional hosts, topology, access levels, service descriptions, scoped tools, logs, countermeasures, trace and recovery. No host OS shell, external scanning or real exploitation.
- **Investigation desk / WHAXON:** source-linked evidence, hypotheses, timeline, contradictions, provenance, annotations, reports. Evidence integrity and truth remain distinct.
- **Communications:** Marlowe terminal-only live dialogue; Secure Mail for documents and formal instructions; other contacts with bounded knowledge and persistent availability.
- **Economy:** fictional credits, equipment/tool licenses, optional contracts, reputation and consequential upgrades; no mandatory grinding.
- **Desktop:** functional keyboard/mouse navigation, window focus, shortcuts, task switching, readable states, audio/visual feedback and save/resume.

## Monaco vertical slice: acceptance scenario
Fresh profile boots into a usable desktop. An urgent VIOLETTA message arrives. Player reads the contract, chooses to accept, then identifies a suspicious harbor transfer using either:
A. **Human route:** courier correspondence, social register, and a corroborating independent source; or
B. **Technical route:** scoped fictional access to a harbor records host, access timeline and independent manifest metadata.
Routes require different actions, not merely different files. Both support a defensible deduction. A mixed route works. Player can make a plausible wrong inference, get specific non-spoiling feedback, or deliberately deliver, withhold, or leak an artifact. Heat and deadline pressure have understandable warnings and recoverable setbacks. Debrief shows consequences and opens the next job. Existing four Monaco canon outcomes remain reachable.

## Implementation architecture
Preserve the Go deterministic reducer, VFS, persistence, provenance, campaign canon, and typed Wails bridge after regression review. Add contract/network/trace/economy domain reducers and an event log; all GUI and CLI operations dispatch the same typed commands. Never let presentation code independently mutate mission truth. Save migration is versioned and tested. Separate fictional simulation from real machine access. Prefer progressive replacement of desktop screens over a wholesale engine rewrite.

## Build order and stop gates
**R0 Inventory:** exhaustive clickable control inventory, startup and full Monaco action traces, dependencies, assets, and save compatibility; classify KEEP / REWORK / REPLACE. Record observed versus assumed behavior.
**R1 Core loop:** playable contract -> network/investigation -> choice -> debrief in headless tests with two independent routes, wrong hypotheses, failure, recovery, save/reload.
**R2 Native interaction:** wire every visible control; mouse/keyboard parity, focus, windows, contextual feedback and responsive desktop; screenshot comparisons at approved 1672x941 and small resolution.
**R3 Monaco content:** authored clues, simulated hosts, source reactions, rewards, costs, Marlowe boundaries and two meaningful routes.
**R4 Campaign:** migrate selected 14 main + 6 optional operations only after Monaco player acceptance. Preserve all 24 anchor combinations and three endings.
**R5 Release:** accessibility, performance, clean Kali .deb install, asset rights, external playtests, quality gate and regression CI.

## Required tests
- New player completes first meaningful deduction within 10 minutes without outside instruction: at least 4/5 testers, including at least 3 nontechnical testers.
- Median clarity, agency and engagement >=4/5 over first three hours, with no invented scores.
- Every displayed interactive control has an observable action or explicit disabled reason.
- GUI and CLI reach identical state for equivalent operations.
- Two independent Monaco routes, mixed route, wrong hypothesis, heat timeout, recovery, all four outcomes and save/reload are automated.
- No unintended real network, shell or financial activity; all hosts and transactions fictional.
- Exact approved visual comparison and owner signoff are separate from gameplay acceptance.
- Do not call a phase complete based solely on green CI.

## Immediate next engineering tasks
1. Instrument native action dispatch and generate a control-to-handler inventory.
2. Add a deterministic contract-and-fictional-network prototype behind a feature flag.
3. Write Monaco end-to-end test scripts for both independent routes and recovery.
4. Replace the initial passive document-reading sequence with the contract -> recon -> decision loop.
5. Capture actual native screenshots and compare against the approved PNG before final visual work.

## Non-goals
No real hacking, unrestricted shell access, online multiplayer, procedural truth generation, or full 30+25 campaign expansion in the first redesign milestone.
