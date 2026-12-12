# Kali Linux playtest package

## Package scope

The native candidate workflow builds and smoke-checks the application on Linux, Windows and macOS. Its Linux job assembles an amd64 `cypher-game` Debian package only when the workflow is manually dispatched, after engineering work is complete. Ordinary pushes do not create or upload new Debian packages. The package installs the app, desktop launcher, original CYPHER icon, installation notes, project rights notice, and retained Wails license notice. It does not install a model, runtime server, telemetry, service, or system-wide data. Save profiles remain in the installing user's configuration directory and are kept when the package is removed.

The package is an unreleased playtest build, not a commercial release or a grant to redistribute CYPHER. The repository and CI artifact are public. It currently targets Debian-family amd64 systems with GTK 3 and WebKitGTK 4.1. The installer uses the host package manager to resolve those system libraries.

## Current package plan

The earlier artifact from native runtime run [48993783221](https://github.com/andreipath26/CYPHER/actions/runs/48993783221) at `ce470ee` is an intermediate engineering build, not the planned first player test package. Its historical SHA-256 was:

```text
867584488b171d5a5fe895dff7cf88d859b429415cd50300107b147730f27231
```

Do not treat that artifact as the final engineering candidate. The final playtest package will be built from the reviewed branch head after all implementation work and candidate CI have completed. The selected candidate branch is PR [#1](https://github.com/andreipath26/CYPHER/pull/1); its latest commit and CI state are recorded in [implementation status](IMPLEMENTATION_STATUS.md).

## Build from a manually dispatched native CI checkout

After all code work and candidate CI are complete, manually dispatch the native candidate workflow on the final branch. The Linux job builds, smoke-checks and packages the same commit:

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

The remaining owner step after the engineering candidate is ready is to install the newly dispatched package on the target Kali system and perform the first real-player pass. This repository workflow has no authenticated manual-dispatch session in the current environment, so the final package cannot be generated until the owner signs in to GitHub and dispatches it. Installation does not establish clean-machine compatibility for every Kali release or G10 clearance. Public distribution still requires the separate rights, asset, notices, and platform release review.
