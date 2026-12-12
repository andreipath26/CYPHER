# CYPHER OS — Development build usage guide

Current scope: functional native workstation, playable selected campaign (14 main and 6 optional operations), training investigations and initial fictional world. This is an unreleased development build, not a finished or release-cleared game. The approved art reference remains unchanged.

## Start and profiles

Use the native executable built according to the native workflow. Boot, log in, open Applications and select a tool. Virtual profile names are lowercase identifiers. Log out before switching profiles. Each profile saves its own files, settings, conversations and investigation; shut down from System. Damaged saves are preserved and may be recovered from the previous valid backup. No external service or real Bureau account is needed.

Settings → Language persists the preferred locale. English is complete; partial draft control labels are available for Simplified Chinese, Russian, Spanish, Brazilian Portuguese and German. French, Japanese and Korean remain disabled until their catalogs exist. Untranslated controls and all campaign, evidence, document and dialogue content remain in English; locale completion awaits native-language review.

Windows move by dragging the title bar and resize from the lower-right corner. For keyboard control, focus a window title bar, press an arrow key to move it, or press Shift+an arrow key to resize it. The title bar announces these shortcuts to assistive technology. Right-click the empty desktop for application search. `Ctrl+Alt+T` opens Terminal; `Ctrl+Alt+1` through `4` switch workspaces; `Alt+F4` closes the active window. In Terminal, Up/Down navigates command history and Tab completes a command.

## Investigate without knowing Unix

Open WHAXON and select Provenance training or Composite proof training. Load scoped network, select an authorized host and read its records. Findings appear from observed sources. Independently corroborate, validate and seal verified findings only. Use Document Analysis for metadata, hashes and comparisons. Board links express reasoning; they do not prove truth. Composite proof requires both authored fragments in the right order. Preview report, inspect rubric and explicitly confirm submission. Archive preserves observed source bytes and seals. Export writes to the virtual Evidence folder. The supplied synthetic image and calibration audio are training fixtures.

## Campaign candidate

Select **Start campaign**, read the VIOLETTA message in Secure Mail, then accept the contract in WHAXON. Read only the assigned fictional records, validate and seal a complete independent route, preview the decision and explicitly confirm it. Archive the closure before continuing. The playable launch selection includes 14 main and 6 optional operations, through the three Arctic endings; locked optional cases unlock as the main story advances. In the terminal, use `campaign status`, `campaign next`, `campaign side <SIDE-ID>`, and `mission options`. Foundation and native runtime CI passed on Linux, Windows and macOS at commit `8d6b201` (runs [48979986340](https://github.com/andreipath26/CYPHER/actions/runs/48979986340) and [48979986218](https://github.com/andreipath26/CYPHER/actions/runs/48979986218)). G06 visual and external human-playtest acceptance remain open. The remaining 16 main and 19 optional operations are planned, not playable.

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
