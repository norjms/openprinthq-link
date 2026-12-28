# Privacy

OpenPrintHQ Link collects no personal data and has no telemetry.

## What the site connector sends, and where

- **To the hub you pair it with, and nowhere else:** the list of printers it finds on your network
  (address, family, name, model and serial number as the printer announces them), and the printer
  traffic the hub asks for, such as status, file uploads and camera streams. The hub is your own
  OpenPrintHQ installation, or one you chose to use.
- **On your local network:** it listens for printers announcing themselves (SSDP and mDNS) and asks
  for them. These messages stay on the local network.
- **To GitHub, when automatic updates are on:** a request for the latest release, once a day, and the
  download of a new release. GitHub sees the request as it would any download. Automatic updates are
  not built yet: today the site connector does not update itself or contact GitHub.

## What stays on the computer

The settings, the site's private key and, on Windows and macOS, a log. On Windows they are in
`%ProgramData%\OpenPrintHQ Link`, which only the service and administrators can read (`ArtisanHub Link` up
to 0.2.1; an update moves them). On macOS they are in
`/Library/Application Support/OpenPrintHQ Link`, with the same limit. In Docker they are in the `/data` volume, and on
Linux in the folder you choose with `-data`. The log holds printer addresses and
connection events, never printer passwords or access codes, which the site connector never sees.

## Removing it

On Windows and macOS, uninstalling removes the program, its service, its settings, its key and its log. Elsewhere,
delete the program and its folder or volume.
