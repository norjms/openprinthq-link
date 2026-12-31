# OpenPrintHQ Link

OpenPrintHQ Link connects an OpenPrintHQ hub to 3D printers on another network.
Use it when the hub runs in the cloud and the printers are at home, or when one
hub runs a farm spread over several sites.

Link has two parts:

- **Link Hub** runs next to the hub. The OpenPrintHQ installer sets it up when
  you choose to.
- **Link Site** runs on one always-on computer at each place with printers.
  It finds the printers on that network and carries printer traffic to the hub.

The site connector only makes outgoing connections (HTTPS on port 443). Nothing
on the printer network is opened to the internet, and no router or firewall
changes are needed.

Printers keep working the way they do on a local network: control, file upload,
and camera all pass through, so the farm and OrcaSlicer talk to each printer
with its own protocol.

## Status

Design and prototype. The prototype in this repository has carried real
traffic from printers at a home network to a hub in Oracle Cloud. See
[docs/spike.md](docs/spike.md) for what was tested and what it found.

Early releases are out on the
[Releases page](https://github.com/norjms/openprinthq-link/releases): installers
for Windows (MSI, x64 and Arm) and macOS (pkg), and site connector programs for Linux, macOS and Windows. Both container images below are published too.

## Documents

- [How Link works](docs/design.md): pairing, the connection, addresses,
  discovery, security, updates, packaging, and the installer flow.
- [Prototype results](docs/spike.md)

## Platforms

| Platform | Package |
| --- | --- |
| Windows 10 and 11, x64 and Arm | installer (MSI), not signed yet |
| macOS 13 or later, Intel and Apple silicon | installer (pkg), signed and checked by Apple |
| Linux x86-64 and arm64 | plain program; packages are planned |
| Docker, amd64 and arm64 | ghcr.io/norjms/openprinthq-link |

Installing the site connector needs administrator rights, because it runs as a
system service that starts with the computer.

Link replaces the OpenPrintHQ client app and broker for reaching printers on
another network. See [section 12 of the design](docs/design.md#12-replacing-the-openprinthq-client-app-and-broker).

## License

GNU Affero General Public License v3.0 only. See [LICENSE](LICENSE).

## Trying the preview on Windows

Download the installer from the [Releases page](https://github.com/norjms/openprinthq-link/releases) and open it. In the
hub's settings, under Printers, make a pairing code. The page shows a line with the hub's address and the code: right-click
Start, choose **Terminal (Admin)**, and run it. It writes both into Link's settings and starts it again:

```powershell
$d="$env:ProgramData\OpenPrintHQ Link"; Set-Content "$d\config.ini" '[link]','hub=https://<your hub>','code=<code>'; Remove-Item "$d\site.json" -ErrorAction Ignore; Restart-Service OpenPrintHQLink
```

Or give both to the installer: `msiexec /i OpenPrintHQLink-<version>-x64.msi HUBURL=https://<your hub> PAIRCODE=<code>`.

The service is called **OpenPrintHQ Link** and keeps its log in `C:\ProgramData\OpenPrintHQ Link`.

Up to 0.2.1 it was called ArtisanHub Link. Installing a newer version over it replaces it and takes its settings,
pairing and key along, so the site doesn't have to be paired again.

## Trying the preview on a Mac

Open `OpenPrintHQLink-<version>.pkg` from the [Releases page](https://github.com/norjms/openprinthq-link/releases). It
is signed, and checked by Apple. Then, in Terminal, with the hub's address and a pairing code:

```sh
sudo openprinthq-link connect https://<your hub> <code>
```

`sudo openprinthq-link log` shows what it does, and `sudo openprinthq-link uninstall` removes it with its settings and key.

## Docker

On one always-on Linux machine at the printer site (host networking, so it can hear printers announce
themselves):

```sh
docker run -d --name artisanhub-link --restart unless-stopped --network host \
  -e LINK_HUB=https://<your hub> -e LINK_PAIR_CODE=<code> -e LINK_NAME="Home" \
  -v artisanhub-link:/data ghcr.io/norjms/openprinthq-link:latest
```

The code is used once; the site keeps its key and pairing in the `/data` volume. Printers that do not
announce themselves can be added with `-e LINK_PRINTERS=moonraker=192.168.1.20,octoprint=192.168.1.21`.

How printers are found: Bambu Lab printers by their SSDP announcements (UDP 2021, shared with other programs
that listen for them), Klipper and OctoPrint by mDNS, and Prusa printers on the Buddy firmware (MK4, MK4S,
Core One, XL, MINI), which announce nothing, by asking each address of the site's own /24 network on port 80
whether PrusaLink answers, every ten minutes. `LINK_PROBE=off` turns that off.

## Code signing policy

Free code signing provided by [SignPath.io](https://about.signpath.io/), certificate by [SignPath Foundation](https://signpath.org/). The project is applying for this, and no release is signed yet.

The [code signing policy](CODE_SIGNING.md) says what will be signed and how. What Link
stores and sends is in [privacy](PRIVACY.md).

## Building the prototype

Go 1.25 or later:

```sh
go build ./cmd/link-hub
go build ./cmd/link-site
```

## Container images

`packaging/docker/Dockerfile` builds OpenPrintHQ Link for printer sites (`ghcr.io/norjms/openprinthq-link`) and
`packaging/docker/server.Dockerfile` builds the server side (`ghcr.io/norjms/openprinthq-link-server`), which
the OpenPrintHQ installer runs in the hub's stack. Both are built from the repository root for amd64 and arm64.
