# Code signing policy

Free code signing provided by [SignPath.io](https://about.signpath.io/), certificate by [SignPath Foundation](https://signpath.org/).

No release is signed yet. OpenPrintHQ Link is preparing its application to
[SignPath Foundation](https://signpath.org/), which gives open source projects free code signing for Windows
through [SignPath.io](https://about.signpath.io/). This page says how signing works once that is in place.
Until then, check a download against the `SHA256SUMS` file of its release.

## What will be signed

- The Windows installers (`OpenPrintHQLink-<version>-x64.msi` and `-arm64.msi`) and the
  `link-site.exe` program inside them.
- Only files built from this repository. They are built by the
  [Release workflow](.github/workflows/release.yml) on GitHub-hosted runners from a tag on `main`,
  and SignPath checks that each file came from that workflow before it signs it.
- Every release is approved by hand before it is signed.

The Mac installer and the program for Linux are not signed yet. The Mac installer will be signed with the maintainer's
Apple Developer ID and checked by Apple. Every release has a
`SHA256SUMS` file that lists all of its files.

## Team

| Role | Members |
| --- | --- |
| Committers and reviewers | [James Norman](https://github.com/norjms) |
| Approvers | [James Norman](https://github.com/norjms) |

Committers may change the source. Changes from anyone else are reviewed by a reviewer before they are
merged. Approvers approve each signing request. Everyone in these roles uses multi-factor
authentication for GitHub, and will for SignPath.

## Privacy

See [PRIVACY.md](PRIVACY.md). OpenPrintHQ Link sends nothing anywhere except to the hub its owner
pairs it with.

## Reporting a problem with a signed file

Report it privately as described in [SECURITY.md](SECURITY.md).
