# Ink Tools 4.8.1

## Archive.org access

Open Library → START → SELECT or Monitor → Downloads → A. Press A for a single-use QR valid for three minutes. Use a phone on the same trusted Wi-Fi. The console generates a new self-signed HTTPS certificate each time. Inspect the certificate on the phone and compare all 64 SHA-256 digits with the console before entering credentials. Stop if unavailable or different. Never install a root certificate. This is a local Ink form. The console sends your credentials to Archive.org over HTTPS. B closes pairing. By default sessions stay in RAM for up to eight hours or until restart.

### Ink Vault

After signing in press Y and enter a random eight-digit PIN twice. Use Left and Right to select each digit, A to enter and X to correct. B cancels. Wait for "Session saved". After reboot open Account in either app and press A to unlock. The worker loads the saved session and retries locked Archive.org jobs. X twice signs out locally and deletes the saved file, including if you forget the PIN. This does not revoke the session at the provider.

The console saves only session cookies and their local deadline in MUOS/InkData/archive.vault. The file uses AES-256-GCM and Argon2id (64 MiB, three passes, random salt). The PIN travels through a local Unix socket. Avoid predictable digits and keep the card secure. Someone with a copy can try guesses offline. The local limit is 30 days from sign-in or an earlier reported expiry. The server may revoke access sooner. Check the console clock. If the session is rejected, sign out and pair again. Locked files may require additional permissions.

Locked Archive.org downloads retry once on successful sign-in. A refusal after login may indicate a revoked session or account restrictions. Other sources stop on 401/403. No account data is forwarded to them or to redirect destinations. Only download content you have permission to access.

## Install

Back up SD1. Merge MUOS from the ZIP into the root of SD1. Keep all five Ink apps together. Install Scrappy with its bundled ARM64 LÖVE runtime first. For automatic startup, also merge Optional-Autostart/MUOS and enable user scripts in muOS. Launching an Ink app starts the workers even without hooks. Use SD2 for ROMs. Reboot after installation.

## First download

Connect Wi-Fi. Open Applications → Ink Library, select GBC and press A on uCity. START opens the queue. B returns or exits while the worker keeps running. Check Ink Downloads or the Downloads tab in Ink Monitor. A completed transfer signals Ink Index to rescan. Scrappy artwork depends on the configured provider and matching title.

## Catalogues

Edit MUOS/InkData/sources.txt on SD1 as UTF-8 without BOM. One source per line. Leave demo for the open-source [uCity](https://github.com/AntonioND/ucity) example or remove it. Only use trusted sources and games you have permission to download. No games are bundled. Prefer HTTPS. Avoid secrets in URLs because the cache is plain text.

    demo
    rgsx
    https://example.org/catalog.json
    rgsx https://example.org/api

Replace example addresses. The RGSX adapter reads public snapshot platforms and games with direct links. Private logins and other RGSX workflows are unsupported. A simple HTTP JSON catalogue can use relative file and image links.

    {"games":[{"system":"GBC","name":"Example","file":"Example.gbc","url":"Example.gbc","region":"World","cover":"cover.png","preview":"shot.png"}]}

Include size_bytes and sha256 for verification. Use PNG or JPEG up to 2048 × 2048 and 3 MB. Press Y on Systems to refresh. Cached results remain available offline.

## Public RGSX catalogue

New installations enable demo and rgsx. For upgrades add rgsx on its own line in MUOS/InkData/sources.txt. Remove that line and refresh to disable it. The worker checks the public manifest at startup and every 24 hours. Press Y on Systems to check now. After a network failure it keeps the last successful catalogue and retries in 15 minutes. Cached metadata lives on SD1. Game downloads require a connection and SD2.

Ink uses one compatible source per mapped system. It skips torrent files, ROM hack collections, and unsupported platforms. Some hosts restrict downloads. Availability, artwork and permission to download are separate from catalogue visibility. No account credentials are supplied.

## RAR and Nintendo 64

Ink Library automatically extracts one supported ROM from a RAR on SD2. For Nintendo 64 use .z64, .v64 or .n64. ZIP and 7z downloads are unchanged. Keep room for both the archive and ROM plus 64 MiB. Ink Monitor prioritizes active transfers. Ink Index refreshes after a successful install.

A validated ROM is installed without replacing existing files. Identical files are skipped. The archive is removed only after verification. A small .rar.rom receipt under SD2/.ink maps the download to the actual filename.

For Choose or Conflict, open SD2/.ink on a computer with hidden files visible. Inspect the retained .rar, manually extract your chosen ROM into ROMS under the correct system, then cancel the waiting job with X. Remove the archive manually once satisfied. A retries extraction of the retained file. If it is damaged, remove that RAR before retrying. Encrypted, split or oversized archives and large dictionaries may be unsupported.

## Controls

- Library — X searches across systems. A types, X deletes, START applies. In Games use L/R for filters, left/right for regions, Y for favourites and SELECT for a random entry.
- Downloads — A pauses or retries, X requests cancellation, Y toggles history. Leave 64 MiB free on SD2. Partial files under .ink can resume if the server supports ranges and validators. After fixing storage or network issues retry with A. Check the console path /tmp/ink41/hub for worker status.
- Updater — X checks releases, START shows notes, A requests installation and A confirms. Only supported packages with GitHub SHA-256 digests qualify. Back up both cards first. Y requests restoration of the most recent package backup. Reboot manually after installation or restoration. The initial local version baseline assumes Ink Tools 4.8.1 and Scrappy 8.0.8. The muOS entry is informational. Follow the [official instructions](https://muos.dev/release/current) for firmware.
