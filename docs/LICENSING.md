# Rights and distribution

## Current policy
CYPHER is being developed as a potential commercial game. No owner-approved public source-code or asset redistribution license exists. Public repository visibility does not grant an open-source license. Until an explicit owner decision, retain the existing default copyright position: no new public license grant. This is a conservative development policy, not an assertion of ownership over third-party materials or a final EULA.

**Selected development and planned release model:** proprietary commercial game, with a separate documented license for any SDK components or creator content the owner elects to release. Third-party components retain their own licenses. Do not add a blanket MIT/GPL/Apache license to CYPHER without authorization. The owner must approve the commercial model/source and asset terms; G10 must additionally approve the actual distribution notices, EULA, asset/model/voice rights and platform packaging. The instruction to finish G01 is interpreted as authorization to retain the conservative proprietary-by-default development policy, without granting new rights. Exact commercial distribution terms, SDK licenses and clearance of shipped assets must be approved before G10; no final EULA approval is inferred.

## Verified direct dependency
Wails v2.17.0: MIT license, verified from the version-specific upstream LICENSE. See [retained notice](third-party/WAILS-LICENSE.txt) and https://github.com/wailsapp/wails/blob/v2.17.0/LICENSE. Root Go module has no declared external module dependencies; the native module requires Wails, whose transitive dependencies must be reviewed separately. Go runtime/toolchain notices are collected with native build evidence.

## Dependency and asset process
CI collects resolved module versions/checksums, root license/notice files, Go notices, binary SHA-256 and embedded build information, and resolved go.mod/go.sum for each target. Missing notices are explicit review items; inventory is not a license classification or redistribution authorization. System GTK/WebKitGTK, WebView2 and macOS WebKit/runtime distribution obligations depend on what the final installer actually bundles. G10 requires the platform-specific inventory and verified rights, including all transitive module obligations, not just the Wails license.

The approved desktop PNG is retained as a design reference, not a bundled game asset. Original CYPHER logo/wallpapers and fictional organizations must be cleared before distribution. Do not copy Kali/OffSec or Bond franchise branding, likenesses, voices, code or game assets. All generated or authored assets require recorded provenance and rights review; third-party fonts/audio/model weights need explicit redistribution permission. The example theme's declared license is scoped to the example data, not the game. CI artifacts are development evidence, not authorized commercial releases.

## Release checklist
Owner-approved source/asset license policy; final per-platform module/OS dependency notices; source obligations if applicable; complete asset/model/voice register; rights and trademarks check; distribution terms; approved release packages. No commercial release until all items are satisfied.

Native module and checksum files are committed from matching macOS/Windows CI output; lock changes require explicit review. Build-time inventory is not final distribution clearance.

See the [repository rights notice](../RIGHTS.md). G01 development policy is established; G10 release clearance remains mandatory.


## Evaluation-only model artifacts
The development dialogue benchmark uses official Qwen2.5-0.5B-Instruct-GGUF (declared Apache-2.0) and llama.cpp b13171 (MIT). Pinned URLs/checksums are documented in MARLOWE_EVALUATION.md. Weights/runtime are not bundled in CYPHER; release-specific licenses, source/notice obligations, actual binary dependencies, model and voice assets require G10 review. Evaluation success is not redistribution clearance.
