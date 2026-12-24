# Ink for muOS

**Sage Ink** and **Monochrome Paper** give your handheld a printed, pocket-manual look. Browse systems by their hardware drawings, then open a game list with room for both the cover and a gameplay screenshot.

[Download Ink 4.9.0](downloads/) · [MIT License](LICENSE) · [Install the themes](docs/install.md) · [Set up automatic artwork](docs/automation.md) · [Build from source](docs/build.md)

| Sage Ink · Main menu | Monochrome Paper · Configuration |
|:---:|:---:|
| ![Sage menu with Explore selected between Shutdown and Collection](docs/images/sage-menu.png) | ![Paper settings carousel with a large General icon](docs/images/paper-settings.png) |

## Pick your setup

| What you want | What to install |
|---|---|
| New menus, icons, startup screen and screensaver | [Sage Ink](downloads/Sage%20Ink.muxthm) or [Monochrome Paper](downloads/Monochrome%20Paper.muxthm). Each includes all three resolutions. |
| Illustrated system folders and split game view | Add **one** catalogue below. Both themes share it. |
| SD2 file counts and the next system in Explore | Add [Ink Tools 4.9.0](downloads/Ink-Tools-4.9.0.zip). Run Ink Index. |
| Automatic covers, screenshots and a progress display | Add [Scrappy 8.0.8](https://github.com/saitamasahil/scrappy/releases/tag/v8.0.8) on SD1 and follow the [automation guide](docs/automation.md). Startup hooks are optional. |

**Target firmware** · muOS 2612. Check your screen size before replacing catalogue files. Other builds and aspect ratios are unverified.

| Display | Typical handhelds running muOS | Shared catalogue |
|---|---|---|
| 640 × 480 · 4:3 | RG35XX and RG40XX variants with this display | [Download 640 × 480](downloads/Catalogue-640x480.zip) |
| 720 × 720 · 1:1 | RG CubeXX | [Download 720 × 720](downloads/Catalogue-720x720.zip) |
| 1024 × 768 · 4:3 | TrimUI Brick | [Download 1024 × 768](downloads/Catalogue-1024x768.zip) |

[SHA-256 checksums](downloads/SHA256SUMS) · Back up SD1 before merging files. On GitHub, open the desired file and choose **Download raw file**. For release downloads, rename Sage-Ink.muxthm to Sage Ink.muxthm and Monochrome-Paper.muxthm to Monochrome Paper.muxthm before installing.

## Paper sounds

Both themes include six effects for navigation, confirmation, back, errors, option changes and startup. On 640 × 480 and 720 × 720, open **Applications → Ink Monitor**, press **Left** from Overview and choose **Default**, **Paper** or **Silent**. Press **A** and restart muOS. The setting applies across themes.

On TrimUI Brick, install the theme and catalogue only. Use [muOS audio settings](docs/install.md#navigation-sounds) to enable theme sounds.

## Inside Explore

| Sage Ink · 640 × 480 | Monochrome Paper · 720 × 720 |
|:---:|:---:|
| ![Game Boy Advance list with eleven rows and two artwork frames](docs/images/sage-games.png) | ![Square layout with sixteen game rows, cover and screenshot](docs/images/paper-games.png) |

- Move left or right through the main menu and Configuration. The large center drawing marks your selection. Keep the default menu order so the neighboring icons match.
- Explore shows a large drawing for a recognized system. Ink Index adds a file count and a smaller drawing of the next mapped system when available.
- Inside a system, a compact header leaves space for 11 or 16 game rows. Covers and screenshots use separate frames. Color artwork stays in color.
- Collections uses the full width, including the empty state. The DVD screensaver uses the handheld from the boot screen.

The four theme images above are design previews. *Lighthouse Run* is an illustrative example. Actual status icons, captions and controls depend on muOS and the available media. Ink Index adds illustrated placeholders for missing artwork.

**16 illustrated systems** · Game Boy, Game Boy Color, Game Boy Advance, NES, SNES, Nintendo 64, Nintendo DS, PlayStation, PSP, Mega Drive / Genesis, Mega-CD / Sega CD, Dreamcast, Arcade / MAME, Neo Geo, PICO-8 and Ports.

## Ink Tools 4.9.0

[Library, Downloads and Updater](docs/library.md) share a background worker. Library searches catalogues, Downloads manages the queue on SD2 and Updater checks Ink and Scrappy releases. The default sources include the uCity demo and RGSX metadata. Review MUOS/InkData/sources.txt before going online. Only download games you have permission to use.

### Ink Index and Ink Monitor

Copy a game to a recognized folder on SD2. Once Ink Index is running, it checks the library roughly every 30 seconds. With Wi-Fi and Scrappy available, it can fetch missing images. Ink Monitor shows the current title, coverage by platform and failures you can retry.

| Overview · Sage Ink | Diagnostics · Monochrome Paper |
|:---:|:---:|
| ![Ink Monitor showing 983 complete games out of 1248](docs/images/overview.png) | ![Diagnostics showing the startup hook, last SD2 scan and network test](docs/images/diagnostics.png) |

These are desktop captures of Ink Monitor with test data. **78.7%** means 983 of 1,248 eligible files have both images. It measures library coverage.

**Privacy** · With the tools running, automatic downloads are enabled by default. Requests may send game filenames and checksums to ScreenScraper. For local counts only, [pause downloads before first launch](docs/automation.md#local-counts-only).

## Games and rights

**No ROMs, BIOS files, decryption keys or commercial game artwork are included.** Obtain your own games and required system files from lawful sources. Only use content you have permission to use. Artwork providers have their own terms and limits.

Ink is an independent community project. It has no affiliation with muOS, Anbernic, the scraper projects or the platform owners. Names and trademarks belong to their respective owners. Use at your own risk and keep a backup. See [credits and licensing](THIRD_PARTY.md).
