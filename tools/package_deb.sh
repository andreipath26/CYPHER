#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
binary_path="${1:-${repo_root}/native/cypher}"
output_dir="${2:-${repo_root}/dist}"
if [[ ! -x "${binary_path}" ]]; then
  echo "Expected an executable native build at: ${binary_path}" >&2
  exit 2
fi
for tool in dpkg-deb dpkg dpkg-shlibdeps sha256sum; do
  command -v "${tool}" >/dev/null || { echo "Missing required tool: ${tool}" >&2; exit 2; }
done

architecture="${CYPHER_DEB_ARCH:-$(dpkg --print-architecture)}"
if [[ "${architecture}" != "amd64" ]]; then
  echo "This playtest package currently targets amd64; got ${architecture}." >&2
  exit 2
fi
short_sha="${GITHUB_SHA:-$(git -C "${repo_root}" rev-parse --short=7 HEAD 2>/dev/null || printf local)}"
short_sha="${short_sha:0:7}"
package_version="${CYPHER_DEB_VERSION:-0.7.3~alpha1+${short_sha}}"
package_version="${package_version,,}"
if ! dpkg --validate-version "${package_version}"; then
  echo "Invalid Debian package version: ${package_version}" >&2
  exit 2
fi

build_root="$(mktemp -d)"
trap 'rm -rf "${build_root}"' EXIT
package_root="${build_root}/debian/tmp"
mkdir -p "${package_root}"
install -D -m 0755 "${binary_path}" "${package_root}/usr/bin/cypher"
install -D -m 0644 "${repo_root}/packaging/cypher-game.desktop" "${package_root}/usr/share/applications/cypher-game.desktop"
install -D -m 0644 "${repo_root}/packaging/cypher-game.svg" "${package_root}/usr/share/icons/hicolor/scalable/apps/cypher-game.svg"
install -D -m 0644 "${repo_root}/packaging/copyright" "${package_root}/usr/share/doc/cypher-game/copyright"
install -D -m 0644 "${repo_root}/RIGHTS.md" "${package_root}/usr/share/doc/cypher-game/RIGHTS.md"
if [[ -f "${repo_root}/docs/third-party/WAILS-LICENSE.txt" ]]; then
  install -m 0644 "${repo_root}/docs/third-party/WAILS-LICENSE.txt" "${package_root}/usr/share/doc/cypher-game/WAILS-LICENSE.txt"
fi
install -m 0644 "${repo_root}/README.md" "${package_root}/usr/share/doc/cypher-game/README.md"
install -D -m 0644 /dev/stdin "${package_root}/usr/share/doc/cypher-game/INSTALL.txt" <<'EOF'
CYPHER private playtest build

Install from a terminal with:
  sudo apt install ./cypher-game_*.deb

Launch CYPHER OS from the desktop application menu or run:
  cypher

The application stores profile data under the current user's configuration
directory. Removing the package does not remove profile saves.

This package is an early development build, not a commercial release. It does
not include model weights. GTK 3 and WebKitGTK 4.1 are supplied by the system.
EOF

installed_kib="$(du -sk "${package_root}/usr" | cut -f1)"
mkdir -p "${build_root}/debian"
cat >"${build_root}/debian/control" <<'EOF'
Source: cypher-game
Section: games
Priority: optional
Maintainer: CYPHER Playtest Package

Package: cypher-game
Architecture: any
Depends: ${shlibs:Depends}, ${misc:Depends}
Description: offline espionage investigation game
 Private playtest package dependency scan.
EOF
binary_absolute="${package_root}/usr/bin/cypher"
shlibs_output="$(cd "${build_root}" && dpkg-shlibdeps -O -e "${binary_absolute}")"
runtime_depends="$(printf '%s\n' "${shlibs_output}" | sed -n 's/^shlibs:Depends=//p')"
if [[ -z "${runtime_depends}" ]]; then
  echo "Could not derive the native runtime dependencies from the binary." >&2
  exit 2
fi
runtime_depends+="${runtime_depends:+, }xdg-utils"
mkdir -p "${package_root}/DEBIAN"
cat >"${package_root}/DEBIAN/control" <<EOF
Package: cypher-game
Version: ${package_version}
Section: games
Priority: optional
Architecture: ${architecture}
Maintainer: Andrei Bulciu <18661651+andreipath26@users.noreply.github.com>
Depends: ${runtime_depends}
Installed-Size: ${installed_kib}
Homepage: https://github.com/andreipath26/CYPHER
Description: offline espionage investigation game
 CYPHER is an offline espionage thriller played through a fictional
 intelligence workstation. This is a private development playtest build.
EOF

mkdir -p "${output_dir}"
package_path="${output_dir}/cypher-game_${package_version}_${architecture}.deb"
dpkg-deb --build --root-owner-group "${package_root}" "${package_path}"
dpkg-deb --info "${package_path}"
[[ "$(dpkg-deb --field "${package_path}" Package)" == "cypher-game" ]]
[[ "$(dpkg-deb --field "${package_path}" Architecture)" == "${architecture}" ]]
extract_check="${build_root}/check"
dpkg-deb --extract "${package_path}" "${extract_check}"
[[ -x "${extract_check}/usr/bin/cypher" ]]
[[ -f "${extract_check}/usr/share/applications/cypher-game.desktop" ]]
[[ -f "${extract_check}/usr/share/icons/hicolor/scalable/apps/cypher-game.svg" ]]
package_name="$(basename "${package_path}")"
(cd "${output_dir}" && sha256sum "${package_name}" >"${package_name}.sha256")
cat "${output_dir}/${package_name}.sha256"
echo "Created ${package_path}"
