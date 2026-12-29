from compose import compose
from build import *
import tempfile,sys
def check_menu(z,firmware):
 assert z.read('version.txt').strip()==firmware.encode()
 ids='general custom connect access power storage backup'.split()
 if firmware=='2606':ids.insert(4,'core')
 for w in WIDTHS:
  h,_,_,b,*_=geometry(w)
  root=f'{w}x{h}/glyph/muxconfig/'
  assert {v for v in z.namelist() if v.startswith(root)}=={root+k+'.png' for k in ids}
  for j,key in enumerate(ids):
   im=Image.open(BytesIO(z.read(root+key+'.png'))).convert('RGBA')
   assert im.size==(w-16,b-12)
   for i in range(len(ids)):
    x=w//2-8+22*i-11*(len(ids)-1)
    assert bool(im.getpixel((x,b-48))[3])==(i==j),(firmware,key,i)

def verify():
 valid=set()
 if len(sys.argv)>1:
  valid=set(re.findall(r'\{"(\w+)", "(\w+)"',Path(sys.argv[1]).read_text(encoding='utf8')))|{('misc','CONTENT_WIDTH')}
 for name in PALETTES:
  with zipfile.ZipFile(DEST/(name+'.muxthm')) as z:
   assert z.testzip() is None
   check_menu(z,'2612')
   with zipfile.ZipFile(DEST/'2606'/(name+'.muxthm')) as alt:
    assert alt.testzip() is None
    check_menu(alt,'2606')
    def common(a):
     return {f:a.getinfo(f).CRC for f in a.namelist() if '/glyph/muxconfig/' not in f and f!='version.txt'}
    assert common(alt)==common(z)
   for cue in ('navigate','confirm','back','option','error','startup'):
    path='sound/'+cue+'.wav'
    assert z.read(path)==(ROOT/path).read_bytes()
   with zipfile.ZipFile(BytesIO(z.read('assets.muxzip'))) as assets:
    assert assets.testzip() is None
    paths={f.casefold():f for f in assets.namelist()}
    assert len(paths)==len(assets.namelist())
    for w in WIDTHS:
     posters=set()
     for k,n in names.items():
      res=f'{w}x{geometry(w)[0]}'
      assert (DEST/'Catalogue'/res/'MUOS/info/catalogue'/(n+'.ini')).is_file()
      posters.add(assets.getinfo(paths[f'catalogue/Folder/InkV3_{w}/{k}.png'.casefold()]).CRC)
      data=assets.read(f'catalogue/{n}/InkV3_{w}/default.png')
      tile_img=Image.open(BytesIO(data))
      assert tile_img.size==(w,geometry(w)[3])
      region=(w//2,0,w,geometry(w)[3])
      assert tile_img.crop(region).tobytes()==frames(w).crop(region).tobytes()
      for alias in {n,k,*aliases.get(k,[])}:
       assert Image.open(BytesIO(assets.read(paths[f'catalogue/Folder/InkV3_{w}/{alias}.png'.casefold()]))).size==(w,geometry(w)[3])
     assert len(posters)==len(names)==28
   files=z.namelist()
   assert len(set(f.lower() for f in files))==len(files)
   assert all(not f.startswith('/') and '..' not in f.split('/') for f in files)
   for res in ['640x480','720x720','1024x768']:
    for m,n in [('muxlaunch',8),('muxconfig',7)]:
     assert len([p for p in files if p.startswith(res+'/glyph/'+m+'/') and p.endswith('.png')])==n
    assert res+'/image/screensaver.png' in files
    assert z.read(res+'/image/wall/muxcollect.png')==z.read(res+'/image/wall/default.png')
    for mod in MODS+['default']:
     assert z.read(res+'/image/wall/'+mod+'.png')==z.read(res+'/image/wall/default.png')
     assert res+'/scheme/'+mod+'.ini' in files
     assert Image.open(BytesIO(z.read(res+'/image/wall/'+mod+'.png'))).size==tuple(map(int,res.split('x')))
   print(name,len(files),'entries')
 for f in DEST.rglob('*'):
  if f.suffix in ['.png','.bmp']:
   with Image.open(f) as im:im.load()
  if f.suffix=='.ini':
   c=ConfigParser();c.optionxform=str;c.read(f,encoding='utf8')
   if valid and f.parent.name=='scheme':
    unknown={(s,k) for s in c.sections() for k in c[s]}-valid
    assert not unknown,unknown
 with tempfile.TemporaryDirectory() as tmp:
  p=Path(tmp);src=p/names['GBA']
  save(src/'box/A.png',Image.new('RGB',(800,900)))
  save(src/'preview/B.png',sample(False).getvalue())
  save(src/'preview/A.png',b'bad')
  save(p/'games.csv','filename,title,metadata\nC,Lost Game,2001\n')
  for w in WIDTHS:
   out=p/str(w)
   compose(src,'GBA',w,out,p/'games.csv',3)
   assert len(list((out/'OptionalTriggers').rglob('*.png')))==2
   for stem in ['A','B','C','default']:
    assert Image.open(out/'MUOS/info/catalogue'/src.name/'InkPanel'/(stem+'.png')).size==(w,geometry(w)[3])
 print('OK')
if __name__=='__main__':verify()


