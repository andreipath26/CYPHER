# CYPHER OS — Development build usage guide

Current branch: gameplay-first redesign engineering candidate. The existing native workstation, selected campaign definitions (14 main and 6 optional operations), training investigations and fictional world are being retained while Monaco is rebuilt first. This guide describes the implemented candidate controls, not a human-playtested or release-cleared game. The approved art reference remains unchanged.

## Start and profiles

Use the native executable built according to the native workflow. Boot, log in, open Applications and select a tool. Virtual profile names are lowercase identifiers. Log out before switching profiles. Each profile saves its own files, settings, conversations and investigation; shut down from System. Damaged saves are preserved and may be recovered from the previous valid backup. No external service or real Bureau account is needed.

Settings → Language persists the preferred locale. English is complete; partial draft control labels are available for Simplified Chinese, Russian, Spanish, Brazilian Portuguese and German. French, Japanese and Korean remain disabled until their catalogs exist. Untranslated controls and all campaign, evidence, document and dialogue content remain in English; locale completion awaits native-language review.

Windows move by dragging the title bar and resize from the lower-right corner. For keyboard control, focus a window title bar, press an arrow key to move it, or press Shift+an arrow key to resize it. The title bar announces these shortcuts to assistive technology. Right-click the empty desktop for application search. `Ctrl+Alt+T` opens Terminal; `Ctrl+Alt+1` through `4` switch workspaces; `Alt+F4` closes the active window. In Terminal, Up/Down navigates command history and Tab completes a command.

## Investigate without knowing Unix

Open WHAXON and select Provenance training or Composite proof training. Load scoped network, select an authorized host and read its records. Findings appear from observed sources. Independently corroborate, validate and seal verified findings only. Use Document Analysis for metadata, hashes and comparisons. Board links express reasoning; they do not prove truth. Composite proof requires both authored fragments in the right order. Preview report, inspect rubric and explicitly confirm submission. Archive preserves observed source bytes and seals. Export writes to the virtual Evidence folder. The supplied synthetic image and calibration audio are training fixtures.

## Monaco: your first contract (no terminal required)

1. On a fresh profile, the simulated boot and Introduction / Getting Started / Help page prepare the five-window Monaco workspace. Select **Open VIOLETTA briefing**. Secure Mail contains the formal contract; read it before accepting. If no campaign has been started, open WHAXON and select **Start campaign** or **Request VIOLETTA briefing**.
2. Select **Accept VIOLETTA** in Secure Mail or WHAXON. The explicit confirmation starts the private viewing (45 minutes of active simulated time). Acceptance does not choose an outcome. WHAXON's Network/Scope screen tracks the relay; the Network Map desktop shortcut opens that screen too.
3. Begin with the discovered auction gateway. Scan it to discover linked records systems. Each first scan takes 30 seconds and adds 2 trace. Technical records require a scan of their assigned host before retrieval. Human-custodian records instead require interviews; the courier needs an invitation reference from the seating register you have already read.
4. Choose how to collect records. Quiet retrieval takes 2 minutes and adds 8 trace. Burst retrieval takes 30 seconds and adds 35 trace. A human interview takes 3 minutes without adding relay trace. You can combine approaches. An acquired record is not an observed finding until you select **Read**; the file then also becomes available in File Manager and Terminal. Reading and analyzing legitimate acquired records does not require performing the acquisition again.
5. The **Trace** meter and operation log show consequences. Reaching 100 trace interrupts the viewing, as do an expired viewing window or repeated attempts to contact out-of-scope hosts. **Cool down** costs four minutes and reduces trace by up to 50 points. The first interruption offers **Accept delayed viewing**, which resets the clock/trace and retains acquired evidence; a second interruption ends the attempt. The game never contacts the actual hosts.
6. Compare both candidate documents and form your reasoning in WHAXON. **Findings** lists observed evidence; validate it against independent material before sealing it. Seal both independently corroborating findings for a supported route. Use **Board**, Document Analysis, or your source-linked notebook for your own hypothesis and notes. You can request help from Marlowe in her Terminal tab.
7. Under **Reports**, choose where to deliver the selected document. A preview describes the selection and comparison/provenance status. **Confirm irreversible decision** records the consequential choice; the candidate allows the four existing canonical outcome categories (including decisions made on incomplete evidence). Confirmation is separate from evidentiary certification, and the fictional payment reflects the outcome and strength of the evidence. See **Contract debrief**, Secure Mail's operational debrief, and Operations Calendar → Finances for the outcome and credits. No actual payment occurs.
8. Archive the completed or failed operation, then **Continue campaign** to the next assignment. Optional operations become available as the story progresses. Subsequent selected campaign operations retain the earlier evidence-pair and choice mechanics until the improved Monaco loop is accepted and adapted to them. The 16 deferred main and 19 deferred optional operations remain outside the selected launch scope.

Older accepted Monaco saves retain the existing file-based workflow for compatibility; use a new profile for the redesigned relay mechanics. Avoid modifying or deleting your existing save to test the redesign.

## Monaco terminal controls

All `net` commands are fictional game commands; there is no real socket, host scanner, shell or external network access. The GUI and Terminal use the same engine actions.

| Virtual command | Effect |
|---|---|
| `campaign start confirm` | Request the first contract if it has not already been issued. |
| `mail read m01-brief` | Read formal terms. |
| `mission accept confirm` | Explicitly accept the contract. |
| `net status` | View your relay state, discovered/scanned hosts, records acquired and trace. |
| `net scan auction.example` | Scan the initial fictional gateway; discover its permitted links. |
| `net scan <host>` | Scan a discovered, assigned host. |
| `net acquire <source-id> quiet` | Quiet technical acquisition from a scanned host. |
| `net acquire <source-id> burst` | Fast technical acquisition at greater trace cost. |
| `net acquire <source-id> interview` | Request an available custodian's record; seating reference may be required. |
| `net cooldown` | Spend four minutes to reduce relay trace. |
| `whaxon network` | View the authorized fictional hosts and projected sources. |
| `cat <acquired-virtual-path>` | Observe the acquired record; paths run under `/opt/bureau/monaco/`. |
| `whaxon findings`, `whaxon validate <finding-id>`, `whaxon seal <finding-id>` | Review, validate and preserve findings. |
| `mission options`, `mission progress` | Review choices and operation state. |
| `mission preview <choice-id>` | Preview a canonical delivery choice and obtain a confirmation token. |
| `mission confirm <token> confirm` | Commit the previewed choice. |
| `mission recover confirm` | Use the one available recovery window. |
| `mission debrief`, `world ledger` | Review the closure and fictional credits. |
| `mission archive confirm`, `campaign next` | Archive the outcome and continue. |

Use the source ID for acquisition, and the actual virtual path shown by the operation result for reading (not a guessed filename). Examples of source IDs include `seating`, `correspondence`, `access-log`, `time-register`, `document-a` and `document-b`.

Earlier campaign engineering tests and native-runtime checks passed at `8d6b201` ([Foundation 48979986340](https://github.com/andreipath26/CYPHER/actions/runs/48979986340), [native runtime 48979986218](https://github.com/andreipath26/CYPHER/actions/runs/48979986218)). They predate the redesign; they do not prove this candidate's complete gameplay or owner acceptance. See the [baseline rebuild audit](GAMEPLAY_REBUILD_AUDIT.md) and [implementation status](IMPLEMENTATION_STATUS.md) for boundaries.

## Terminal

Type `help` for virtual commands. Examples: `ls`, `cat`, `grep`, `diff`, `sha256sum`, `whaxon scope`, `whaxon findings`, `whaxon evidence`, `marlowe hello`. The profile's persistent notebook is `~/Documents/Notes.txt`, also openable in the editor. In WHAXON, after reading a record, use the Player notebook panel to add a source-linked note without entering a command. You can also use `notebook add "text"` to append a note, `notebook list` to read numbered entries, and `notebook link <observed-source-id> "text"` during an investigation to cite a record already read in that case. `notebook delete <line> confirm` and `notebook clear confirm` require explicit confirmation. Quote paths and multiword arguments. There is no host shell or external command execution. Enter `marlowe` alone in the desktop shell to open her chat tab.

## Marlowe and contacts

Marlowe is always available while logged in. Use the Terminal's Marlowe tab for free text. For example, ask about radios, novels or music, then say "tell me more". Say "My favorite music is jazz" to save an explicit preference, "What is my favorite music?" to recall it, or "Actually my favorite music is piano" to correct it. Memory and settings displays preferences and controls proactive chat, export and deletion. Authored dialogue keeps up to 200 recent exchanges, bounded save-backed older transcript segments, a topical episode index and five preference categories. An opt-in local adapter is experimental; authored rules remain the default and no local model is required to play. Clearing chat removes retained social memories but does not delete exported copies.

Secure Messenger is for independent contacts, not Marlowe. Vance provides behavioral interpretation, Shaw investigative perspective, Ruiz transactional context. Select a contact and send a message; away contacts may answer when virtual time advances. For consultations, select an observed source and explicitly consent. You can ask about a previously shared record; replies identify only the record ID and remind you to seek independent corroboration. Opinions are not automatically verified facts. Ruiz's optional favor does not change authorized scope. Use Operations Calendar → Favors to accept, decline or settle; Finances shows fictional credits.

## World and mail

Formal mail and reference attachments arrive through simulated active time. Read or save an attachment through Secure Mail; saved files appear in virtual Downloads. Browse only registered .example sites. Bulletin updates and pending events are visible in Operations Calendar. No elapsed real-world absence penalty or external delivery.

## Add-ons and limitations

Software Manager accepts bounded declarative .cypherpack theme packages; inspect, confirm and activate. It is not a host software installer. Restore stock theme at any time. Other add-on types remain planned. Current audio is synthetic training media; production voice, exact visual approval, external human playtests and owner-machine installation acceptance remain open. See [G05 status](G05_IMPLEMENTATION.md), [campaign status](IMPLEMENTATION_STATUS.md) and [roadmap](../ROADMAP).

## Experimental native local model
With a separately obtained and reviewed llama-server executable and the pinned Qwen GGUF from MARLOWE_EVALUATION.md, launch the native binary with `--dialogue-runtime /absolute/path/to/llama-server --dialogue-runtime-sha256 REVIEWED_EXECUTABLE_SHA256 --dialogue-model /absolute/path/to/model.gguf`. This is a developer option, not a game command. The launcher checks file sizes and digests, starts a loopback-only process, and falls back to authored dialogue if startup fails. Open Terminal → Marlowe for background generation, composing progress and Cancel reply. Operational topics use authored responses. The shell's one-shot marlowe command still uses authored rules. No automatic download, bundled weights, hard OS sandbox or enforced RSS ceiling. Live candidate integration and human acceptance are still to be verified; this is experimental.

Native UI exposes older transcript segments and topical episode notes, and routes ordinary one-shot Marlowe shell dialogue through the same experimental adapter while reserved administrative commands stay deterministic. A pinned-model Linux native smoke passed at `ce8ce1a`; this remains an optional experiment, not a selected production model or sustained human dialogue acceptance. Stock native smoke is validated independently on Linux, Windows and macOS.

## Latest handler mechanics
Progress-aware hints escalate through four levels every 90 seconds of active virtual time without progress, or through explicit requests even if optional messages are muted. New source reads, validations, seals and composite proof acceptance reset the hint clock. Completed assessments suppress further hints. The authored training contradiction has a three-second virtual typing/silence beat, with ordinary chat available; the native clock checks pending silence deadlines at 250 ms intervals without forcing high-frequency ordinary save writes. Transcript records a presentation marker, not a spoken line. Campaign-specific flags and confrontation are implemented in the selected G07/G08 operations. Actual wall-clock timing depends on active session, UI scheduling and save latency.

Type `marlowe hint` or use Request investigation hint repeatedly for more explicit guidance. In the composite training assessment only, `ask about the contradiction` exercises a silent reaction once its claim has been refuted. Ordinary shell dialogue uses the experimental adapter when enabled; administrative commands stay deterministic.
