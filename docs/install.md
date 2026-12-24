# Install Ink on muOS 2612

You can use the menus without a network connection, a second card or the optional apps. For the illustrated Explore layout, install the matching catalogue too.

## Before you copy anything

1. Shut down the handheld and back up SD1. Include `MUOS/theme`, `MUOS/info/catalogue`, `MUOS/application` and `MUOS/hook`. Record your current theme and box art settings.
2. Choose the catalogue for your actual screen. Use 640×480 on matching RG35XX / RG40XX models, 720×720 on RG CubeXX or 1024×768 on TrimUI Brick. All layouts write the same filenames. Install only one.
3. Extract the catalogue ZIP on your computer. Merge its top-level `MUOS` folder into the root of SD1. Confirm that `SD1:/MUOS/info/catalogue/Folder.ini` exists. If you see `MUOS/MUOS`, the copy is one level too deep.

The catalogue replaces matching layout INIs for Folder and the supported systems. It affects other themes using that catalogue. If you keep your catalogue elsewhere, use its active location for theme-only use. Ink Index requires the SD1 path above.

## Activate a theme

1. Copy the chosen `.muxthm` to `SD1:/MUOS/theme/`. If your build requires a folder, open the file as a ZIP and extract its contents directly into `MUOS/theme/Sage Ink/` or `MUOS/theme/Monochrome Paper/`. Keep `assets.muxzip` intact beside `name.txt`.
2. For theme-only Explore, merge the catalogue ZIP's `OptionalTriggers/MUOS` into SD1. **Skip existing files.** These tiny placeholder PNGs let muOS display system posters without replacing your own folder pictures. Ink Index can create missing triggers itself.
3. Safely eject the card and boot. Under **Configuration → Customisation**, open the theme picker and select your theme. Reapply it after an update so muOS loads the bundled assets.
4. Use English, the default item order and count, theme navigation, native-size glyphs and default font size. In Explore use list mode, **Box Art → Front** and zero padding. Choose **DVD** for the bouncing screensaver.

## Check the result

- On the main menu, move left and right. If icons disappear, reset menu and glyph overrides and reselect the theme.
- Open a recognized folder such as `GBA`. Expect a large system drawing, then a long list inside the folder. Counts require Ink Index. Custom sorting or hidden entries can change the apparent next system.
- If the native list flashes through the poster, turn off box art transitions. The optional startup hook can change this setting automatically.
- If you see a blank frame, check the file names. For a game named `Example.gba`, the SD1 catalogue paths are

```text
MUOS/info/catalogue/Nintendo Game Boy Advance/box/Example.png
MUOS/info/catalogue/Nintendo Game Boy Advance/preview/Example.png
```

The system directory uses the full catalogue name even if your ROM folder is called GBA. Match the filename stem exactly, including region tags. Two games with the same stem in one system share an artwork destination.

## Update or remove

Back up any custom layouts and aliases first. Repeat the copy and theme selection with the new files. To revert, select a stock theme, stop any Ink startup hooks and restore the backed-up layouts and theme folders. Remove only files added by Ink. Keep your games, saves and newly acquired artwork. If you installed Ink Tools, follow the separate removal steps in the automation guide first.

### Adaptive artwork on 640×480 and 720×720

Install the matching Catalogue ZIP for your display and Ink Tools 4.9.0 alongside the theme. Keep just one catalogue resolution active. Ink Index needs the ROM card mounted to generate per-game borders. Without Index, the native images still display without dynamic borders. The first scan may take longer on large libraries.

Scrappy keeps using the original box and preview folders. Index writes transparent layers in InkFrame_640 or InkFrame_720 and uses a small transparent marker in the resolution subfolder of box for missing covers. Do not copy these markers into the main box folder. Return to the game list after a scan to refresh cached artwork. Ink Library checks local artwork for installed titles first.

## Navigation sounds

On TrimUI Brick, skip Ink Tools. In muOS audio settings, set **Navigation Sound** to **Theme** and turn on **Startup Chime**. Restart muOS after changing the settings.

### Ink Monitor 4.9.0 on 640×480 and 720×720

Select Sage Ink or Monochrome Paper 3.2.0. Open Applications → Ink Monitor and press Left from Overview to reach Sound. Choose with Up or Down, press A to apply and restart muOS to reload its audio cache.

Default uses system sounds. Paper uses the active theme's sounds. Both enable the startup chime. Silent disables navigation sounds and the chime. These settings follow you across themes. The navigation volume stays unchanged. Startup playback depends on device support and boot passcode settings.

Paper includes navigation, confirmation, back, error, option and startup effects. Monitor plays the option effect when changing tabs. Other menus choose their own muOS event.
