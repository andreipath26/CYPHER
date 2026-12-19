# Kali Linux playtest package

## Package scope

The native candidate workflow builds and smoke-checks the application on Linux, Windows and macOS. A separate package job waits for the full platform matrix and assembles an amd64 `cypher-game` Debian package only for a manual dispatch or a marked final candidate-branch push. Before packaging, it verifies successful Foundation, G05 native-model and G05 hybrid runs on the preceding code commit (marked push) or the selected commit (manual dispatch). The redesigned workflow derives the correct branch instead of using the old campaign branch. Ordinary pushes do not create or upload Debian packages. The package installs the app, desktop launcher, original CYPHER icon, installation notes, project rights notice, and retained Wails license notice. It does not install a model, runtime server, telemetry, service, or system-wide data. Save profiles remain in the installing user's configuration directory and are kept when the package is removed.

The package is an unreleased playtest build, not a commercial release or a grant to redistribute CYPHER.
## Gameplay-first redesign package (pending verification)

The redesign branch `design/gameplay-first-redesign-20261219` is now eligible for the gated package workflow. The package job also adds a clean Kali Rolling container test: install the generated `.deb` with apt, launch the installed native game under Xvfb as an unprivileged user with a fresh configuration directory and external networking disabled, and require native smoke markers. This verifies installation and scripted operation in a clean Kali container when it passes; it does not replace independent human playtesting or validation on the owner's physical Kali system. The native screenshot workflow is also added for the candidate. At documentation time, these new checks have not run successfully; no redesigned `.deb`, new screenshot artifact or checksum is asserted here. Do not download the historical package below expecting the redesign.

## Latest published baseline playtest artifact (historical)

The latest package on the current main UI baseline was produced by Native runtime workflow [49107634462](https://github.com/andreipath26/CYPHER/actions/runs/49107634462) from commit `3e44500`, with the package job gated on the matching Foundation, native platform, and G05 checks. Download the [cypher-game-deb-amd64 artifact](https://github.com/andreipath26/CYPHER/actions/runs/49107634462/artifacts/16673363590). It contains `cypher-game_0.7.3~alpha1+3e44500_amd64.deb` (package SHA-256 `a3624e30e311c7e6fb344170319a4d8c67508eadb0eb5c7dd9ba087b071b62cd`; artifact ZIP SHA-256 `a12fbe0786f349af4f16d4e2fc4ba20e755777fb83dac15411cc9a9ce8150bd2`). This artifact predates both the PR #3 desktop repairs and the PR #4 gameplay-first redesign, and does not include them. G06 visual comparison and owner acceptance remain open.
 The repository and CI artifact are public. It currently targets Debian-family amd64 systems with GTK 3 and WebKitGTK 4.1. The installer uses the host package manager to resolve those system libraries.

## Current package plan

The earlier artifact from native runtime run [48993783221](https://github.com/andreipath26/CYPHER/actions/runs/48993783221) at `ce470ee` is an intermediate engineering build, not the planned first player test package. Its historical SHA-256 was:

```text
867584488b171d5a5fe895dff7cf88d859b429415cd50300107b147730f27231
```

Do not treat that artifact as the final engineering candidate. Candidate `0bc3b40` passed Foundation [49006551127](https://github.com/andreipath26/CYPHER/actions/runs/49006551127) and native runtime [49006551086](https://github.com/andreipath26/CYPHER/actions/runs/49006551086) on Linux, macOS and Windows. G05 model smoke and full hybrid acceptance passed on `c98722a` ([native smoke](https://github.com/andreipath26/CYPHER/actions/runs/49010733282), [hybrid run and blind review artifact](https://github.com/andreipath26/CYPHER/actions/runs/49010733347)). PR [#1](https://github.com/andreipath26/CYPHER/pull/1) merged into main as [`c5bbfd4`](https://github.com/andreipath26/CYPHER/commit/c5bbfd400bf4fea636306eb31033b4a5455f96a1) on 2026-12-13. Final candidate commit `40691367c557a6c06c2e769d3e3859b6ea449fda` passed Foundation and native runtime checks on Linux, Windows and macOS; the package job also confirmed the successful G05 Foundation/model/hybrid runs on its parent `c98722a`. Workflow [49012524492](https://github.com/andreipath26/CYPHER/actions/runs/49012524492) completed successfully and published the [cypher-game-deb-amd64 artifact](https://github.com/andreipath26/CYPHER/actions/runs/49012524492/artifacts/16633537093). It contains `cypher-game_0.7.3~alpha1+4069136_amd64.deb` and its `.sha256` file. Package SHA-256: `454e7c00ae1142617b732d18d4ef05dccb8d5a112cfd7fed0a2e3e7c12c33dfb`. GitHub artifact ZIP SHA-256: `b6ab42fbccc5e6a11747ac003d5a278bdbe3a9d15d01f7e138aae18bd68eb898`. The artifact is retained until 2027-03-12.

## Build the final candidate package

The final candidate is produced by a dedicated commit whose message begins `Build final Kali package`. The workflow rebuilds and smoke-checks all supported native platforms, then requires successful Foundation plus both G05 workflows on its parent code commit before the Linux package job starts. `workflow_dispatch` remains available, but follows the same CI gates on the selected commit. On the redesign branch, request the marked package commit only after the new code checks are green, or dispatch for the verified code commit. Candidate `4069136` is the first package produced by this gated process; its `.deb`, checksum and artifact expiry are recorded above.

```sh
bash tools/package_deb.sh native/cypher dist
```

The script writes a versioned `.deb` and adjacent SHA-256 file under `dist/`. It refuses non-amd64 builds and fails if the native binary is missing. In CI, the matching artifact is named `cypher-game-deb-amd64`.

## Install on Kali

Once the redesigned candidate artifact is published, download and extract its `cypher-game-deb-amd64` ZIP (only one package version in the directory). Verify the included SHA-256 file, then install the `.deb` with apt so system dependencies are resolved:

```sh
sha256sum -c cypher-game_*.deb.sha256
sudo apt install ./cypher-game_*.deb
```

Launch **CYPHER OS** from the desktop application menu or run `cypher` in a terminal. To remove the app while preserving playtest saves:

```sh
sudo apt remove cypher-game
```

## Owner testing and release work

The remaining owner steps are to install the verified redesigned playtest package on the target Kali system, perform the first real-player pass and file bugs. A successful package CI run does not establish clean-machine compatibility for every Kali release or close G10 rights, asset, notices and platform-release review.
