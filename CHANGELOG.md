# Changelog

## [3.3.1-test.2] — 2026-12-29

### Ink themes for TrimUI Brick (issue #2)

- Package the seven-position muOS 2612 menu with unpacked artwork for both themes.
- Match Collection to the Explore list area at 1024 × 768 and retain the 180 px status padding.
- Move poster art and titles down 64 px and add the Nintendo Game and Watch folder alias.
- Separate fresh-install folder triggers so existing artwork can be skipped.

## [3.3.1-test.1] — 2026-12-28

### Ink themes for TrimUI Brick (issue #2)

- Bundle each theme with its own unpacked catalogue for muOS 2606.0.
- Set the 1024 × 768 status padding to 180. Keep the 3.3.0 posters and layouts unchanged pending screenshots.

## [4.9.0] — 2026-12-24

- Ink Monitor adds a Sound tab for Default, Paper and Silent.
- Sage Ink and Monochrome Paper 3.2.0 share six Paper effects for muOS 2612.
- Added 1024 × 768 themes and a catalogue for TrimUI Brick by [@dmaglio](https://github.com/Dasqez/muos-ink/pull/1). Ink Tools still support 640 × 480 and 720 × 720 only.

## [4.8.1] — 2026-12-23

- Ink Index, Library and the offline compositor now measure the cover separately from translucent Scrappy shadows. Original PNG files stay intact.
- Update both theme packages to 3.1.1 for 640×480 and 720×720.

- Show artwork headings only with the game panel. Empty History, Search and Explore now use a clear background.

## [4.8.0] - 2026-12-23

- Ink 3.1.0 themes and matching catalogue layouts use proportional cover frames and larger 4:3 previews.
- Index refreshes transparent frames after scraping and during scans. Library prefers installed artwork and falls back to online artwork. Both show illustrated missing media.

## [4.7.1] — 2026-12-23

- Fix local QR sign-in in browsers that suppress the form origin under no-referrer. Keep strict origin validation.

## [4.7.0] — 2026-12-23

- Add optional PIN-protected Ink Vault sessions to Ink Library and Ink Monitor. Resume locked jobs on unlock.

## [4.6.0] — 2026-12-23

- Add local HTTPS pairing for Archive.org, temporary sessions and queue recovery in Ink Library and Ink Monitor.

## [4.5.1] � 2026-12-23 (Ink Tools)

- Reserve a new SD2 filename when the driver rejects no-replace rename. Stop automatic retries on HTTP 401.

## [3.0.1] — 2026-12-23 (themes)

- Use fixed 24 px PNGs for volume and brightness and a compact inverted meter above the footer at both resolutions.

## [4.5.0] — 2026-12-23

- Added single-ROM RAR extraction, Nintendo 64 catalogue support, conflict handling and verified cleanup.
- Prioritize active jobs in Monitor and refresh Index after installation.

## Ink Tools 4.4.0 — 2026-12-23

- Added public RGSX metadata sync, offline startup and daily refresh in Ink Library.
- Scan each system folder once when checking installed titles.

## Ink Tools 4.3.0

- Added Ink Downloads, Library and Updater. See [setup and controls](docs/library.md).
- Added transfer status to Monitor and download-triggered rescans to Index.

## Ink Tools 4.2.0

- Added Mega-CD folder aliases, an unknown-system fallback and dedicated application icons.
- Bundled Ink Index and Ink Monitor together. Startup, wake and network hooks are separate from the manual installation.
- Added a one-time box art transition adjustment to the optional startup hook.

## Ink themes 3.0.0

- Added illustrated main and Configuration menus, full-width Collections, system posters, split artwork layouts and a handheld DVD sprite for both screen sizes.
