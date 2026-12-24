# Ink Tools 4.9.0

**Ink Index** runs in the background. It reads SD2, updates the system posters on SD1 and queues missing images. **Ink Monitor** is the handheld interface for progress, retries and diagnostics. **Scrappy** supplies the LÖVE runtime, Skyscraper engine and image template. Install it separately for the monitor and downloads.

## Install on a two-card handheld

1. Start with muOS 2612 on ARM64, an active Ink theme and the matching catalogue on SD1. Keep each system in a top-level folder such as `SD2:/ROMS/GBA/`. The service reads `/mnt/sdcard/ROMS` and writes under `/mnt/mmc/MUOS`. A single-card library or a relocated catalogue requires changes to the service.
2. Install [Scrappy 8.0.8](https://github.com/saitamasahil/scrappy/releases/tag/v8.0.8) using its muOS package instructions. Keep the hidden `.scrappy` directory. Check for `bin/love`, `bin/Skyscraper.aarch64` and `templates/Cover 2D with Splash & Preview.xml` inside `SD1:/MUOS/application/Scrappy/.scrappy/`.
3. Shut down and back up SD1. Extract the Ink Tools ZIP on your computer. Merge **only the top-level MUOS folder** into SD1. Preserve custom entries in `MUOS/application/Ink Index/aliases.txt` when upgrading. Leave Optional-Autostart aside for now.
4. Decide whether to enable downloads before launching either app. With Wi-Fi available, downloads start automatically by default. ScreenScraper may receive filenames, checksums and platform information. The worker invokes Skyscraper with its own settings. Do not assume it uses your Scrappy account. Respect provider terms and quotas.
5. Insert both cards while powered off. Boot and open **Applications → Ink Monitor**. This starts the service. Opening **Ink Index** directly starts it without a window or requests another scan if already running. Exit and reopen Explore after the first scan.

### Local counts only

Before first launch, create an empty file named `SD1:/MUOS/application/Ink Index/pause` with **no extension**. For this setup you can skip Scrappy and launch Ink Index directly. To resume, install Scrappy and remove the marker while the handheld is off, or press **Y** in Ink Monitor. Pausing persists across restarts. Indexing continues.

## Optional startup, wake and network hooks

The startup hook makes a one-time **global** change when either Ink theme is active. It saves the previous numeric box art transition in `MUOS/application/Ink Index/.transition-before` and sets transitions to off (13) to reduce list flashes. Record your original setting first. Skip these hooks to keep manual launch.

1. With the device off, merge `Optional-Autostart/MUOS` into SD1. Check for `ink-v4.sh` under each of `MUOS/hook/startup`, `awake` and `network_connect`. Leave unrelated hooks intact.
2. Enable **User Hook Scripts** in muOS advanced settings if available. This can enable other installed hooks too. If the setting is unavailable, launch Ink Monitor manually after each restart.
3. Reboot and check **Diagnostics → Startup hook this boot**. A timestamp shows the hook ran. **RUNNING** alone can result from opening the monitor. **NOT SEEN** means no startup marker was recorded this boot.

## What happens when you add a game

After a successful scan the worker waits about 30 seconds before scanning again. It checks recognized folders recursively, skips hidden and empty files, and reuses unchanged poster data. After a read failure it retries in about 15 seconds. The scanner still walks the directory tree on each pass.

The worker waits at least eight seconds after a scan and checks file size and modification time before scraping. It processes one game at a time with a delay between jobs. Finish copying before you expect a match. Keep the handheld awake and online. Missing PNGs go into the system's `box` and `preview` directories. Existing images are preserved. Removing a ROM does not clean up artwork.

Counts represent matching files. A playlist and its discs may count separately. Shell launchers count toward the folder total but are excluded from the scrape queue. Above 9,999 the poster reads **9999+**. The next system follows alphabetical folder order. An unknown folder can receive a generic icon. To map an alternate folder name, add a line such as `My Handheld Games|GBA` to `aliases.txt` and reboot.

## Monitor controls

| Where | Button | Action |
|---|---|---|
| Main tabs | Left / Right or L / R | Switch between Overview, Systems, Errors, Diagnostics, Downloads and Sound |
| Sound | Up / Down, then A | Apply Default, Paper or Silent. Restart muOS to reload sounds. |
| Overview | A | Request a fresh scan |
| Systems or Errors | Up / Down | Browse entries |
| Main tabs | X | Open error history |
| Errors | A | Read details |
| Errors | Start, then A | Release all pending failures for retry in queue order. B cancels. |
| Main tabs | Y | Pause or resume automatic downloads |
| Main tabs | Select | Cycle Auto, Sage Ink, Mono Paper and Night |
| Diagnostics | A | Test the HTTPS connection to ScreenScraper |
| Navigation | B | Back or exit. The background worker continues. |

## Verify one download

Use a legally obtained game with missing artwork in a mapped folder. Press **A** on Overview. Check **SD2 MOUNTED**, the latest scan time and the game name. Once both files arrive, **Complete** should rise. Reopen Explore and check both frames. A successful TLS test confirms connectivity only. Provider limits, an unmatched title or missing source media can still prevent completion.

| Symptom | Check |
|---|---|
| Monitor closes immediately | Check Scrappy's LÖVE files and `Ink Monitor/monitor.log`. |
| Missing card or read error | Check SD2's uppercase ROMS directory, SD1 free space and the matching Ink Folder.ini. |
| Engine missing or render failed | Check the Skyscraper binary, libraries and XML template. |
| Fetch failed | Check Wi-Fi, device date and time, then run the connection test. Wait for any provider limit to clear before retrying. |
| Incomplete | Check the system alias and game name. Supply a missing PNG manually if the provider lacks it. |
| Old errors remain | The log includes historical failures. Compare current coverage and the files on SD1. |

Under `SD1:/MUOS/application/Ink Index/`, inspect `status.txt`, `errors.tsv` and `retry.json` when present. Temporary state in `/tmp/ink41` resets on reboot. Redact personal filenames and paths before sharing logs.

## Remove Ink Tools

Restore your preferred navigation sound and startup chime in muOS. Shut down. Back up all five Ink app folders and MUOS/InkData, including the saved transition value. Remove only the three Ink hook scripts and the Ink Index, Monitor, Library, Downloads and Updater folders from SD1. Boot and restore the previous box art transition in muOS settings. Leave Scrappy and downloaded images in place if you still use them. Restore your backed-up catalogue if you also remove the themes.
