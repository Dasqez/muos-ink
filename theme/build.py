"""Build the two theme archives and matching resolution-specific catalogue layouts."""
from art import *
import zipfile,random,shutil,re
from configparser import ConfigParser
DEST=ROOT/'build'
MODS=['muxplore','muxhistory','muxsearch']
PALETTES={'Sage Ink':'#9DA7A2','Monochrome Paper':'#E7E7E7'}
def save(file,content):
 file.parent.mkdir(exist_ok=True,parents=True)
 if isinstance(content,str):file.write_text(content,encoding='utf-8')
 elif isinstance(content,bytes):file.write_bytes(content)
 else:content.save(file)
def archive(directory,out):
 out.parent.mkdir(parents=True,exist_ok=True)
 with zipfile.ZipFile(out,'w',zipfile.ZIP_DEFLATED) as z:
  for f in sorted(directory.rglob('*')):
   if f.is_file():z.write(f,f.relative_to(directory).as_posix())
def ini(data):
 return '\n'.join('['+sec+']\n'+''.join(f'{k}={v}\n' for k,v in entries.items()) for sec,entries in data.items())
def scheme(w,bg):
 h,head,foot,b,top,rows,cover,shot=geometry(w)
 ink=INK[1:];bg=bg[1:]
 data=dict(background=dict(BACKGROUND=bg,BACKGROUND_ALPHA=255,BACKGROUND_GRADIENT_DIRECTION=0),
  font=dict(FONT_LIST_SIZE=pick(w,17,20,27),FONT_HEADER_SIZE=pick(w,14,16,22),FONT_FOOTER_SIZE=pick(w,13,15,21),FONT_PANEL_SIZE=16,FONT_LIST_PAD_LEFT=38,FONT_LIST_PAD_RIGHT=12),
  glyph=dict(HEADER=24,FOOTER=20,LIST=22,GRID=42),
  status=dict(ALIGN=1,PADDING_RIGHT=180 if w==1024 else 71),date=dict(DATETIME_ALIGN=3,DATETIME_TEXT=ink,PADDING_RIGHT=12),
  header=dict(HEADER_HEIGHT=head,HEADER_BACKGROUND_ALPHA=0,HEADER_TEXT=ink,HEADER_TEXT_ALIGN=2,PADDING_LEFT=122,PADDING_RIGHT=207),
  footer=dict(FOOTER_HEIGHT=foot,FOOTER_BACKGROUND_ALPHA=0,FOOTER_TEXT=ink),
  list=dict(LIST_DEFAULT_BACKGROUND_ALPHA=0,LIST_DEFAULT_RADIUS=2,LIST_DEFAULT_BORDER_WIDTH=0,LIST_DEFAULT_TEXT=ink,LIST_DEFAULT_GLYPH_RECOLOUR=ink,LIST_DEFAULT_GLYPH_RECOLOUR_ALPHA=255,LIST_DEFAULT_GLYPH_PAD_LEFT=9,LIST_DEFAULT_GLYPH_PAD_RIGHT=8,LIST_DEFAULT_LABEL_LONG_MODE=1,LIST_DEFAULT_SHADOW_ALPHA=0,LIST_FOCUS_SHADOW_ALPHA=0,LIST_FOCUS_BORDER_WIDTH=0,LIST_FOCUS_BACKGROUND=ink,LIST_FOCUS_BACKGROUND_ALPHA=255,LIST_FOCUS_GRADIENT_START=255,LIST_FOCUS_GRADIENT_STOP=255,LIST_FOCUS_GRADIENT_DIRECTION=0,LIST_FOCUS_TEXT=bg,LIST_FOCUS_GLYPH_RECOLOUR=bg,LIST_FOCUS_GLYPH_RECOLOUR_ALPHA=255,LIST_DISABLED_TEXT='515755'),
  help=dict(HELP_BACKGROUND=bg,HELP_BORDER=ink,HELP_TITLE=ink,HELP_CONTENT=ink,HELP_RADIUS=2),
  dialogue=dict(DIALOGUE_BACKGROUND=bg,DIALOGUE_BORDER=ink,DIALOGUE_TITLE=ink,DIALOGUE_CONTENT=ink,DIALOGUE_OPTION=bg,DIALOGUE_SELECTION=ink,DIALOGUE_SHADOW_ALPHA=0,DIALOGUE_SHADOW_ALPHA_FOCUS=0),
  counter=dict(COUNTER_BACKGROUND=ink,COUNTER_TEXT=bg,COUNTER_BORDER_COLOUR=ink,COUNTER_RADIUS=1,COUNTER_PADDING_TOP=head+6),
  notification=dict(MSG_BACKGROUND=ink,MSG_BORDER=ink,MSG_TEXT=bg,MSG_RADIUS=2),
  bar=dict(BAR_WIDTH=292 if w==640 else 332,BAR_HEIGHT=44,BAR_RADIUS=2,BAR_BACKGROUND_ALPHA=255,BAR_BORDER_ALPHA=255,BAR_PROGRESS_WIDTH=220 if w==640 else 260,BAR_PROGRESS_HEIGHT=14,BAR_PROGRESS_RADIUS=0,BAR_PROGRESS_BACKGROUND_ALPHA=255,BAR_PROGRESS_ACTIVE_BACKGROUND_ALPHA=255,BAR_ICON_ALPHA=255,BAR_Y_POS=h-foot-56,BAR_BACKGROUND=ink,BAR_BORDER=ink,BAR_PROGRESS_BACKGROUND='414845' if bg=='9DA7A2' else '555555',BAR_PROGRESS_ACTIVE_BACKGROUND=bg,BAR_ICON=bg),
  keyboard=dict(OSK_BACKGROUND=bg,OSK_BORDER=ink,OSK_TEXT=ink,OSK_TEXT_FOCUS=bg,OSK_ITEM_BACKGROUND_ALPHA=0,OSK_ITEM_BACKGROUND_FOCUS=ink,OSK_ITEM_BACKGROUND_FOCUS_ALPHA=255,OSK_ITEM_SHADOW_ALPHA=0,OSK_ITEM_SHADOW_ALPHA_FOCUS=0),
  roll=dict(ROLL_TEXT=ink,ROLL_BACKGROUND=bg,ROLL_SELECT_TEXT=bg,ROLL_SELECT_BACKGROUND=ink,ROLL_SELECT_BACKGROUND_ALPHA=255,ROLL_BORDER_COLOUR=ink),
  charging=dict(CHARGER_BACKGROUND=bg,CHARGER_TEXT=ink),
  verbose=dict(VERBOSE_BOOT_BACKGROUND=bg,VERBOSE_BOOT_TEXT=ink),
  image_list=dict(IMAGE_LIST_ALPHA=255,IMAGE_LIST_RADIUS=0,IMAGE_LIST_RECOLOUR_ALPHA=0,IMAGE_LIST_PAD_LEFT=0,IMAGE_LIST_PAD_RIGHT=0,IMAGE_LIST_PAD_TOP=0,IMAGE_LIST_PAD_BOTTOM=0),
  misc=dict(CONTENT_ALIGNMENT=0,CONTENT_ITEM_COUNT=pick(w,10,14,16),CONTENT_WIDTH=w-28,CONTENT_HEIGHT=b-12,CONTENT_PADDING_LEFT=14,CONTENT_PADDING_TOP=6))
 for sec in ['battery','network','bluetooth']:
  data[sec]={sec.upper()+'_'+state:ink for state in (['NORMAL','ACTIVE','LOW'] if sec=='battery' else ['NORMAL','ACTIVE'])}
 data['navigation']={'NAV_'+k+'_'+v:ink for k in 'LR UD A B C X Y Z MENU'.split() for v in ['GLYPH','TEXT']}
 split=dict(misc=split_list(w),
  font=dict(FONT_LIST_SIZE=pick(w,15,17,24)),glyph=dict(LIST=pick(w,17,17,27)))
 return ini(data),ini(split)
def layout(w,mode='native'):
 h,head,foot,b,top,rows,cover,shot=geometry(w)
 sections=dict(viewport=dict(WIDTH=w,HEIGHT=b,COLUMN_MODE=0))
 if mode=='composed':
  sections['image1']=dict(FOLDER='InkPanel',ALIGN=1)
 else:
  sections['image1']=dict(FOLDER='InkV3_'+str(w),ALIGN=1)
  for n,(folder,(x,y,a,k)) in enumerate(zip(['box','preview'],[cover,shot]),2):
   sections['image'+str(n)]=dict(FOLDER=folder,ALIGN=9,MAX_WIDTH=a,MAX_HEIGHT=k,PAD_LEFT=2*x-w,PAD_TOP=max(0,2*y-b),PAD_BOTTOM=max(0,b-2*y))
  sections["image4"]=dict(FOLDER="InkFrame_"+str(w),ALIGN=1)
 return ini(sections)
def wallpaper(w,bg,name):
 h,head,foot,b,*_=geometry(w)
 rng=random.Random(3107)
 base=bytes(max(0,min(255,round(rng.gauss(128,1.55)))) for _ in range(w*h))
 im=Image.merge('RGB',[Image.frombytes('L',(w,h),base).point(lambda i:i-128+c) for c in bytes.fromhex(bg[1:])]).convert('RGBA')
 d=ImageDraw.Draw(im)
 for y in (head,h-foot-2):d.line((12,y,w-12,y),INK,2)
 paste(im,raster(logo(),(98,42)),62,head//2)
 text(im,80,head//2+14,name.upper().replace('MONOCHROME','MONO'),10,65)
 return im
def splash(w,bg,t):
 h=geometry(w)[0];im=Image.new('RGBA',(w,h),bg)
 paste(im,rendering('GBA',360,next(n for n,v in PALETTES.items() if v==bg)),w//2,h//2-28,True)
 paste(im,raster(logo(),(112,48)),w//2,h//2-30)
 text(im,w//2,h//2+108,t,18)
 d=ImageDraw.Draw(im)
 for i in range(9):
  x=w//2-71+i*16
  d.rectangle((x,h//2+134,x+12,h//2+141),fill=INK if t!='POWER OFF' else None,outline=INK)
 return im.convert('RGB')
def mock(w,wall,body):
 h,head,foot,b,top,rows,cover,shot=geometry(w);im=wall.copy()
 im.alpha_composite(body,(0,head+2))
 text(im,w//2-32,head//2,'< SYSTEMS / GAME BOY ADVANCE >',14,w-316)
 icons=dict(keys())
 for j,k in enumerate(['bluetooth_active','network_active','capacity_80']):
  paste(im,raster(icons['header/'+k],(24,24)),w-181+j*30,head//2)
 text(im,w-86,head//2,"78%",14)
 text(im,w-36,head//2,'11:30',16)
 labels=['Advance Rally','Copper Canyon','Lighthouse Run','Night Circuit','Pocket League','Star Orchard','Wild Coast','Wind Riders','Cloud Drift','Harbour Run','Metro Rally','Sky Circuit','Polar Flight','Winter Run','Sunrise','West Coast']
 dy=(b-top-5)//rows; d=ImageDraw.Draw(im)
 for i,s in enumerate(labels[:rows]):
  y=head+2+top+i*dy
  if i==2:d.rounded_rectangle((12,y,w//2-12,y+dy-2),2,INK)
  d.text((26,y+dy//2),s,font=ImageFont.truetype(FONT,16),anchor='lm',fill=wall.getpixel((4,4)) if i==2 else INK)
 x=16
 for k,label in [('a','Select'),('b','Back'),('x','Options'),('y','Favorite'),('start','Menu'),('select','Search')]:
  paste(im,raster(icons['footer/'+k],(20,20)),x+10,h-foot//2)
  d.text((x+25,h-foot//2),label,font=ImageFont.truetype(FONT,13),anchor='lm',fill=INK)
  x+=w//6
 return im.convert('RGB')



def sample(cover):
 w,h=(156,156) if cover else (192,120)
 im=Image.new('RGB',(w,h),'#ffb364');d=ImageDraw.Draw(im)
 d.ellipse((w-85,h-101,w-21,h-37),'#fff2b0')
 for i,c in enumerate(['#ed744f','#b64b4d','#663858']):
  y=h-48+i*9
  d.polygon([(0,h)]+[(x,y-(x*17%27)//2-abs(x-110)//5) for x in range(0,w+8,8)]+[(w,h)],c)
 d.rectangle((0,h-34,w,h),'#266582')
 rng=random.Random(44)
 for i in range(86):
  x=rng.randrange(w);y=h-rng.randrange(1,34)
  d.line((x,y,x+rng.randrange(2,10),y),'#ffd077' if w-80<x<w-45 else '#53abab')
 dark='#20243e'
 d.polygon([(0,h-47),(74,h-47),(112,h-7),(w,h-3),(w,h),(0,h)],dark)
 for i in range(5):
  x=46-i;y=h-88+i*8
  d.rectangle((x,y,104-x,y+7),['#fff2be','#dc4644'][i%2])
 d.rectangle((43,h-100,61,h-87),dark);d.rectangle((47,h-97,57,h-91),'#ffde72')
 d.polygon([(40,h-100),(52,h-109),(64,h-100)],dark)
 if cover:
  text(im,78,17,'LIGHTHOUSE',23,150,dark);text(im,78,38,'R U N',19,150,dark)
 else:
  text(im,31,9,'0001250',12,60,dark)
  for x,y in [(98,78),(132,64),(161,53)]:
   d.rectangle((x,y,x+24,y+4),dark);d.rectangle((x,y-1,x+24,y),'#67cdbc')
   d.ellipse((x+10,y-12,x+14,y-6),'#fff995',dark)
  d.rectangle((70,61,77,72),dark);d.rectangle((70,63,79,66),'#fffccc')
 f=BytesIO();im.save(f,'PNG');f.seek(0);return f

def build():
 design=DEST/'design'
 save(design/'logo.svg',logo())
 for theme,drawings in systems.items():
  for sys,s in drawings.items():
   save(design/theme/'system'/(sys+'.svg'),svg(s))
   save(design/theme/'system'/(sys+'.png'),rendering(sys,300,theme))
 for w in WIDTHS:
  h,head,*_=geometry(w);res=f'{w}x{h}'
  cat=DEST/'Catalogue'/res/'MUOS/info/catalogue'
  save(cat/'Folder.ini',folder_layout(w))
  for sys,name in names.items():
   save(cat/(name+'.ini'),layout(w))
   for theme in PALETTES:
    icon=tile(w,sys,theme=theme)
    poster=system_view(w,sys,theme)
    folder='InkV3_'+str(w)
    assets=DEST/'assets'/theme/'catalogue'
    save(assets/name/folder/'default.png',icon)
    for alias in folder_names(sys):
     save(DEST/"OptionalTriggers"/res/"MUOS/info/catalogue/Folder/box"/(alias+".png"),Image.new("RGBA",(2,2)))
     save(assets/'Folder'/folder/(alias+'.png'),poster)
  for name,bg in PALETTES.items():
   root=DEST/'themes'/name
   save(root/'name.txt',name)
   save(root/'version.txt','2612')
   save(root/'credits.txt',name+' 3.3.1-test.2\nIBM Plex Mono\n'+(ROOT/'OFL.txt').read_text(encoding='utf8'))
   for cue in ('navigate','confirm','back','option','error','startup'):
    sound=Path('sound')/(cue+'.wav')
    save(root/sound,(ROOT/sound).read_bytes())
   save(root/'font/default.ttf',Path(FONT).read_bytes())
   for k,code in keys():
    # Volume and brightness have no SVG size hint in muOS. Ship fixed-size PNGs only.
    if k.startswith('bar/'):
     (root/'glyph'/(k+'.svg')).unlink(missing_ok=True)
     save(root/'glyph'/(k+'.png'),raster(code,(24,24)))
     continue
    save(root/'glyph'/(k+'.svg'),code)
    save(root/'glyph'/(k+'.png'),raster(code,(24,24) if k.startswith('header') else (20,20)))
   default,split=scheme(w,bg)
   for dest in ([root,root/res] if w==640 else [root/res]):
    save(dest/'scheme/default.ini',default)
    for mod in MODS:save(dest/'scheme'/(mod+'.ini'),split)
   img=root/res/'image'
   wall=wallpaper(w,bg,name)
   save(design/name/res/'wall.png',wall)
   save(img/'wall/default.png',wall)
   menus(root,res,w,name,wall)
   save(img/'wall/muxcollect.png',wall)
   # Artwork headings belong to the selected game, never the empty view.
   for mod in MODS:save(img/'wall'/(mod+'.png'),wall)
   save(img/'screensaver.png',sprite(name))
   boot=splash(w,bg,'POWER ON')
   for path in ['bootlogo.bmp','bootlogo.png','wall/muxstart.png']:save(img/path,boot)
   save(img/'shutdown.png',splash(w,bg,'POWER OFF'))
   save(img/'reboot.png',splash(w,bg,'RESTARTING'))
   demo=mock(w,wall,panel(w,'GBA',sample(True),sample(False),'LIGHTHOUSE RUN','2026  /  PLATFORMER  /  TIDE',158,name))
   save(DEST/'previews'/(name.replace(' ','-')+'-'+res+'.png'),demo)
   save(root/res/'preview.png',demo.resize((int(w*.45),int(h*.45)),Image.Resampling.LANCZOS))
   if w==WIDTHS[-1]:
    archive(DEST/'assets'/name,root/'assets.muxzip')
    archive(root,DEST/(name+'.muxthm'))
    # Build the eight-item carousel in isolation. Keep theme names stable for Ink Monitor.
    from tempfile import TemporaryDirectory
    with TemporaryDirectory() as tmp:
     alt=Path(tmp)/name
     shutil.copytree(root,alt)
     save(alt/'version.txt','2606')
     for width in WIDTHS:
      resolution=f'{width}x{geometry(width)[0]}'
      menus(alt,resolution,width,name,wallpaper(width,bg,name),'2606')
     archive(alt,DEST/'2606'/(name+'.muxthm'))
from views import folder_layout,system_view,menus,sprite,index_assets
if __name__=='__main__':build(); index_assets()



