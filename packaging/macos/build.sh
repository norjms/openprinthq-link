#!/bin/bash
# SPDX-License-Identifier: AGPL-3.0-only
# Makes the Mac installer from the two programs, on a Mac:
#
#   packaging/macos/build.sh VERSION ARM64_PROGRAM X86_64_PROGRAM OUT.pkg
#
# Signed when these are set: MAC_APP_IDENTITY and MAC_INSTALLER_IDENTITY (names of the Developer ID Application and
# Developer ID Installer certificates in the keychain). Also checked by Apple, with the answer stapled to the file, when
# NOTARY_KEY (an App Store Connect API key file), NOTARY_KEY_ID and NOTARY_ISSUER are set.
set -euo pipefail
version=$1 arm=$2 intel=$3 out=$4
here=$(cd "$(dirname "$0")" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
root=$work/root
mkdir -p "$root/Library/OpenPrintHQ Link" "$root/Library/LaunchDaemons" "$root/usr/local/bin"
program="$root/Library/OpenPrintHQ Link/link-site"
lipo -create "$arm" "$intel" -output "$program"
chmod 755 "$program"
if [ -n "${MAC_APP_IDENTITY:-}" ]; then
	codesign --force --timestamp --options runtime --identifier com.openprinthq.link --sign "$MAC_APP_IDENTITY" "$program"
	codesign --verify --strict "$program"
fi
install -m 644 "$here/../../LICENSE" "$root/Library/OpenPrintHQ Link/LICENSE.txt"
install -m 644 "$here/com.openprinthq.link.plist" "$root/Library/LaunchDaemons/"
install -m 755 "$here/openprinthq-link" "$root/usr/local/bin/"
mkdir "$work/scripts" "$work/pages"
install -m 755 "$here/scripts/postinstall" "$work/scripts/"
cp "$here/pages/conclusion.html" "$work/pages/"
cp "$here/../../LICENSE" "$work/pages/LICENSE.txt"
pkgbuild --root "$root" --scripts "$work/scripts" --identifier com.openprinthq.link --version "$version" \
	--ownership recommended "$work/link.pkg"
sign=()
if [ -n "${MAC_INSTALLER_IDENTITY:-}" ]; then sign=(--sign "$MAC_INSTALLER_IDENTITY" --timestamp); fi
productbuild --distribution "$here/distribution.xml" --resources "$work/pages" --package-path "$work" \
	--version "$version" ${sign[@]+"${sign[@]}"} "$out"
if [ -n "${NOTARY_KEY:-}" ]; then
	xcrun notarytool submit "$out" --key "$NOTARY_KEY" --key-id "$NOTARY_KEY_ID" --issuer "$NOTARY_ISSUER" --wait
	xcrun stapler staple "$out"
	spctl --assess --type install --verbose "$out"
fi
