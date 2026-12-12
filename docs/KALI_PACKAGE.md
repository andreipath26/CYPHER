# Kali Linux playtest package

## Package scope

The Linux native candidate workflow builds an amd64 `cypher-game` Debian package after the application compiles and its native smoke checks pass. The package installs the app, desktop launcher, original CYPHER icon, installation notes, project rights notice, and retained Wails license notice. It does not install a model, runtime server, telemetry, service, or system-wide data. Save profiles remain in the installing user's configuration directory and are kept when the package is removed.

The package is an unreleased playtest build, not a commercial release or a grant to redistribute CYPHER. The repository and CI artifact are public. It currently targets Debian-family amd64 systems with GTK 3 and WebKitGTK 4.1. The installer uses the host package manager to resolve those system libraries.

## Verified artifact

Native runtime run [48993783221](https://github.com/andreipath26/CYPHER/actions/runs/48993783221) built the amd64 package at commit `ce470ee`; download the `cypher-game-deb-amd64` artifact from that run. The `.deb` version is `0.7.3~alpha1+ce470ee`. Its verified SHA-256 is:

```text
867584488b171d5a5fe895dff7cf88d859b429415cd50300107b147730f27231
```

## Build from a native CI checkout

After the Linux native candidate has been built and smoke-checked:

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

## Remaining release work

This package path proves build and assembly, not clean-machine compatibility on every Kali release or final G10 clearance. The owner should install this artifact for the first real-player pass; later public distribution still requires the separate G10 rights, asset, notices, and platform release review.
