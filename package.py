"""Assemble the five downloads from clean theme and ARM64 builds."""
from pathlib import Path
import hashlib, io, runpy
import shutil
import zipfile

root = Path(__file__).resolve().parent
build = root / "theme/build"
ink = root / "ink"
out = root / "downloads"
out.mkdir(exist_ok=True)
files = []


def tree(z, folder, prefix="", skip=()):
    if not folder.is_dir():
        raise FileNotFoundError(folder)
    for f in sorted(folder.rglob("*")):
        name = f.relative_to(folder).as_posix()
        if f.is_file() and name not in skip:
            z.write(f, prefix + name)


for theme in ["Sage Ink", "Monochrome Paper"]:
    files.append(Path(shutil.copy(build / (theme + ".muxthm"), out)))

for size in ["640x480", "720x720", "1024x768"]:
    files.append(out / ("Catalogue-" + size + ".zip"))
    with zipfile.ZipFile(files[-1], "w", zipfile.ZIP_DEFLATED) as z:
        tree(z, build / "Catalogue" / size)
        tree(z, build / "OptionalTriggers" / size, "OptionalTriggers/")
        z.write(root / "docs/install.md", "INSTALL.md")

binary = ink / "ink-index"
with binary.open("rb") as f:
    header = f.read(20)
if header[:6] != b"\x7fELF\x02\x01" or header[18:20] != b"\xb7\x00":
    raise ValueError("Build ink-index for Linux ARM64 first")
base = io.BytesIO()
with zipfile.ZipFile(base, "w", zipfile.ZIP_DEFLATED) as z:
    app = "MUOS/application/Ink Index/"
    tree(z, build / app.replace("MUOS/", "Indexer/MUOS/"), app, ("mux_launch.sh", "ink-index", "GO-LICENSE.txt", "glyph/inkindex.png"))
    for name in ("ink-index", "mux_launch.sh", "GO-LICENSE.txt"):
        z.write(ink / name, app + name)
    tree(z, ink / "monitor", "MUOS/application/Ink Monitor/")
    for name in ("Ink Index", "Ink Monitor"):
        icon = name.lower().replace(" ", "") + ".png"
        z.write(build / "themes/Sage Ink/glyph/muxapp" / icon,
                "MUOS/application/" + name + "/glyph/" + icon)
    for event in ("startup", "awake", "network_connect"):
        z.write(ink / "ink-v4.sh", "Optional-Autostart/MUOS/hook/" + event + "/ink-v4.sh")
    z.write(root / "docs/automation.md", "AUTOMATION.md")

files.append(runpy.run_path(str(root / "tools43.py"), init_globals={"base": base})["dest"])
with (out / "SHA256SUMS").open("w", encoding="ascii", newline="\n") as sums:
    for f in files:
        with zipfile.ZipFile(f) as z:
            assert z.testzip() is None and len(z.namelist()) == len(set(z.namelist()))
        print(hashlib.sha256(f.read_bytes()).hexdigest(), f.name, sep="  ", file=sums)

