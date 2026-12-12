# Kali Linux playtest package

## Package scope

The native candidate workflow builds and smoke-checks the application on Linux, Windows and macOS. A separate package job waits for the full platform matrix and assembles an amd64 `cypher-game` Debian package only for a manual dispatch or a marked final candidate-branch push. Before packaging, it verifies successful Foundation, G05 native-model and G05 hybrid runs on the immediately preceding code commit. Ordinary pushes do not create or upload Debian packages. The package installs the app, desktop launcher, original CYPHER icon, installation notes, project rights notice, and retained Wails license notice. It does not install a model, runtime server, telemetry, service, or system-wide data. Save profiles remain in the installing user's configuration directory and are kept when the package is removed.

The package is an unreleased playtest build, not a commercial release or a grant to redistribute CYPHER. The repository and CI artifact are public. It currently targets Debian-family amd64 systems with GTK 3 and WebKitGTK 4.1. The installer uses the host package manager to resolve those system libraries.

## Current package plan

The earlier artifact from native runtime run [48993783221](https://github.com/andreipath26/CYPHER/actions/runs/48993783221) at `ce470ee` is an intermediate engineering build, not the planned first player test package. Its historical SHA-256 was:

```text
867584488b171d5a5fe895dff7cf88d859b429415cd50300107b147730f27231
```

Do not treat that artifact as the final engineering candidate. Candidate `0bc3b40` passed Foundation [49006551127](https://github.com/andreipath26/CYPHER/actions/runs/49006551127) and native runtime [49006551086](https://github.com/andreipath26/CYPHER/actions/runs/49006551086) on Linux, macOS and Windows. G05 model smoke and full hybrid acceptance passed on `c98722a` ([native smoke](https://github.com/andreipath26/CYPHER/actions/runs/49010733282), [hybrid run and blind review artifact](https://github.com/andreipath26/CYPHER/actions/runs/49010733347)). PR [#1](https://github.com/andreipath26/CYPHER/pull/1) remains open and unmerged. A marked package-build commit is now triggering the final gated amd64 playtest package; the artifact link and checksum will be recorded here after CI completes.

## Build the final candidate package

The final candidate is produced by a dedicated commit whose message begins `Build final Kali package`. The workflow rebuilds and smoke-checks all supported native platforms, then requires successful Foundation plus both G05 workflows on its parent code commit before the Linux package job starts. `workflow_dispatch` remains available, but follows the same CI gates.

```sh
bash tools/package_deb.sh native/cypher dist
```

The script writes a versioned `.deb` and adjacent SHA-256 file under `dist/`. It refuses non-amd64 builds and fails if the native binary is missing. In CI, the matching artifact is named `cypher-game-deb-amd64`.

## Install on Kali

Download and extract the `cypher-game-deb-amd64` artifact, then install the `.deb` with apt so system dependencies are resolved:

```sh
sudo apt install ./cypher-game_*.deb
```

Launch **CYPHER OS** from the desktop application menu or run `cypher` in a terminal. To remove the app while preserving playtest saves:

```sh
sudo apt remove cypher-game
```

## Owner testing and release work

The remaining owner steps are to install the final package on the target Kali system, perform the first real-player pass and file bugs. A successful package CI run does not establish clean-machine compatibility for every Kali release or close G10 rights, asset, notices and platform-release review.
