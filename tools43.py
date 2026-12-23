from pathlib import Path
import zipfile,io,sys,hashlib
root=Path(__file__).resolve().parent
sys.path.insert(0,str(root/'theme'))
import art
ink=root/'ink'
hub=ink/'hub'
mon=ink/'monitor'
out=root/'downloads'
app='MUOS/application/Ink '
with zipfile.ZipFile(base) as z:
 files={n:z.read(n) for n in z.namelist()}
for n in list(files):
 if n.endswith('/ink-v4.sh'):files[n]=(ink/'ink-v4.sh').read_bytes()
for p in mon.iterdir():
 if p.is_file():files[app+'Monitor/'+p.name]=p.read_bytes()
for n,k in [('Index','ink-index'),('Library','ink-hub')]:
 b=(ink/k).read_bytes()
 assert b[:6]==b'\x7fELF\x02\x01' and b[18:20]==b'\xb7\x00'
 files[app+n+'/'+k]=b
for p in mon.iterdir():
 if p.suffix in ['.png','.ttf','.txt'] or p.name=='conf.lua':
  files[app+'Library/'+p.name]=p.read_bytes().replace(b'ink-monitor',b'ink-library').replace(b'Ink Monitor',b'Ink Library') if p.suffix=='.lua' else p.read_bytes()
files[app+'Library/main.lua']=('\n'.join([(mon/'main.lua').read_text(encoding='utf-8').split('local function pct')[0],(hub/'ui.lua').read_text(encoding='utf-8'),(hub/'actions.lua').read_text(encoding='utf-8')])).encode()
def png(im):
 b=io.BytesIO();im.save(b,format='PNG');return b.getvalue()
for target in ['Index','Library']:
 for j in range(2):files[app+target+'/missing'+str(j)+'.png']=png(art.placeholder(j))
for theme in art.systems:
 for k in art.titles:
  files[app+'Library/'+theme[0]+k+'.png']=png(art.rendering(k,420,theme))
icons={'Library':'M4 5H10V26H4ZM11 5H17V26H11ZM19 6L24 5L28 25L23 26ZM5 9H9M12 9H16M5 22H9M12 22H16M20 10L24 9',
'Downloads':'M16 3V20M9 13L16 20L23 13M4 18V27H28V18M23 23H24',
'Updater':'M27 13A11 11 0 0 0 6 11M6 4V11H13M5 19A11 11 0 0 0 26 21M26 28V21H19M12 16L15 19L20 13'}
for name,d in icons.items():
 icon='ink'+name.lower()
 files[app+name+'/glyph/'+icon+'.png']=png(art.raster(art.svg(art.path(d),32,32,1.5),(32,32)))
 s=(mon/'mux_launch.sh').read_text(encoding='utf-8').replace('Ink Monitor','Ink '+name).replace('inkmonitor',icon).replace('ui="$base/Ink '+name+'"','ui="$base/Ink Library"').replace('"$hooks" >','"$hooks" "'+('Systems' if name=='Library' else name)+'" >').replace('monitor.log','library.log')
 files[app+name+'/mux_launch.sh']=s.encode()
if (root/'docs/library.md').exists():files['LIBRARY.md']=(root/'docs/library.md').read_bytes()
for dep in ('rardecode','x-sys','qrcode','x-crypto'):
 files['LICENSE-'+dep+'.txt']=(ink/(dep+'-LICENSE.txt')).read_bytes()
dest=out/'Ink-Tools-4.8.1.zip'
with zipfile.ZipFile(dest,'w',zipfile.ZIP_DEFLATED) as z:
 for n,b in files.items():
  if n.endswith('.sh'):assert b'\r' not in b
  z.writestr(n,b)
with zipfile.ZipFile(dest) as z:
 assert not z.testzip()

print(len(files),dest.stat().st_size,hashlib.sha256(dest.read_bytes()).hexdigest())
