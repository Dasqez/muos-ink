from art import *
import shutil
from functools import lru_cache
DEST=ROOT/'build'
aliases.update(NES=['Nintendo Entertainment System','Nintendo Entertainment System (NES)','Nintendo NES'],SNES=['Nintendo Super Nintendo','Nintendo Super Nintendo Entertainment System','Super Nintendo Entertainment System','Nintendo SNES'],N64=['Nintendo 64'],NDS=['Nintendo Dual Screen','DS'])
aliases['MD']+=['SEGA Genesis','SEGA Mega Drive']
def save(f,data):
 f.parent.mkdir(parents=True,exist_ok=True)
 if isinstance(data,str): f.write_bytes(data.encode('utf8'))
 else:data.save(f)
def encode(parts):
 return ''.join('['+key+']\n'+''.join(f'{k}={v}\n' for k,v in section.items()) for key,section in parts.items())
def folder_layout(w):
 return encode(dict(viewport=dict(WIDTH=w,HEIGHT=geometry(w)[3],COLUMN_MODE=0),**{'image'+str(i):dict(FOLDER=key+str(w),ALIGN=1) for i,key in enumerate(['InkV3_','InkHigh_','InkLow_','InkNext_'],1)}))
def sprite(theme):
 im=rendering('GBA',152,theme)
 im.alpha_composite(raster(logo(),(48,21)),(52,34))
 return im
@lru_cache(None)
def graphic(i,size,theme):return icon(i,size,theme)
def menus(root,res,w,name,wall):
 b=geometry(w)[3]
 scheme=encode(dict(misc=dict(NAVIGATION_TYPE=1,CONTENT_WIDTH=w-16,CONTENT_HEIGHT=b-8,CONTENT_ITEM_COUNT=1,CONTENT_ITEM_SPACING=0,CONTENT_PADDING_LEFT=8,CONTENT_PADDING_TOP=4),
 glyph=dict(LIST=-1),list=dict(LIST_DEFAULT_GLYPH_PAD_LEFT=0,LIST_DEFAULT_GLYPH_PAD_RIGHT=0,LIST_FOCUS_BACKGROUND_ALPHA=0,LIST_DEFAULT_TEXT_ALPHA=0,LIST_FOCUS_TEXT_ALPHA=0,LIST_DEFAULT_GLYPH_ALPHA=255,LIST_FOCUS_GLYPH_ALPHA=255,LIST_DEFAULT_GLYPH_RECOLOUR_ALPHA=0,LIST_FOCUS_GLYPH_RECOLOUR_ALPHA=0)))
 for mod,menu,ids,offset in [('muxlaunch',home,'explore collection history apps info config reboot shutdown',0),('muxconfig',conf,'general custom connect access power storage backup',8)]:
  for dest in ([root,root/res] if w==640 else [root/res]):
   save(dest/'scheme'/(mod+'.ini'),scheme)
  for j,key in enumerate(ids.split()):
   im=Image.new('RGBA',(w-16,b-12));d=ImageDraw.Draw(im);cx=w//2-8;cy=int(b*.39)
   for step in [-1,0,1]:
    k=(j+step)%len(menu);x=cx+step*int(w*.326)
    size=([208,106] if w==640 else [244,122])[abs(step)]
    paste(im,graphic(k+offset,size,name),x,cy,True)
    text(im,x,cy+size//2+(21 if not step else 16),menu[k].upper(),(32 if not step else 16),w//2 if not step else w//4)
   for sign in (-1,1):
    x=cx+sign*int(.19*w)
    d.line([(x,cy-10),(x+8*sign,cy),(x,cy+10)],INK,3)
   for idx in range(len(menu)):
    x=cx+22*idx-11*(len(menu)-1)
    d.rectangle((x-7,b-51,x+7,b-45),fill=INK if idx==j else None,outline=INK)
   save(root/res/'glyph'/mod/(key+'.png'),im)
   if not j:
    proof=wall.copy();proof.alpha_composite(im,(8,geometry(w)[1]+8))
    save(DEST/'previews'/(name.replace(' ','-')+'-'+res+'-'+mod+'.png'),proof)
 for dest in ([root,root/res] if w==640 else [root/res]):
  save(dest/'scheme/muxcollect.ini',encode(dict(misc=dict(CONTENT_WIDTH=w-32,CONTENT_PADDING_LEFT=16,CONTENT_ITEM_COUNT=6 if w==640 else 8),glyph=dict(LIST=33),font=dict(FONT_LIST_SIZE=20))))
def system_view(w,sys,theme):
 b=geometry(w)[3];x=w//2
 im=Image.new('RGBA',(w,b),'#9DA7A2' if theme=='Sage Ink' else '#E7E7E7')
 paste(im,rendering(sys,343 if w==640 else 465,theme),x,int(b*.30),True)
 text(im,x,int(b*.62),titles[sys],29 if w==640 else 34,w-32)
 return im
def index_assets():
 app=DEST/'Indexer/MUOS/application/Ink Index'
 save(app/'mux_launch.sh',(ROOT/'mux_launch.sh').read_text(encoding='utf-8-sig'))
 save(app/'aliases.txt',''.join(a+'|'+s+'\n' for s,n in names.items() for a in sorted({s,n,*aliases.get(s,[])})))
 save(app/'blank.png',Image.new('RGBA',(2,2)))
 for w in (640,720):
  b=geometry(w)[3];x=w//2;y=int(.70*b)
  over=Image.new('RGBA',(w,b));text(over,x,y,'9999+ ROMs',20);save(app/str(w)/'overflow.png',over)
  for n in range(100):
   for kind,dx in [('High',-36),('Low',-12)]:
    im=Image.new('RGBA',(w,b))
    text(im,x+dx,y,f'{n:02}',20)
    if kind=='Low':
     text(im,x+28,y,'ROMs',17)
     for side in (-1,1):
      ImageDraw.Draw(im).line((x+side*64,y,x+side*124,y),INK,1)
    save(app/str(w)/(kind+str(n)+'.png'),im)
  for sys in names:
   im=Image.new('RGBA',(w,b))
   obj=rendering(sys,88 if w==640 else 132,'Sage Ink')
   ink=Image.new('RGBA',obj.size,INK);ink.putalpha(obj.convert('L').point(lambda k:255 if k<85 else 0))
   ink.putalpha(Image.composite(ink.getchannel('A'),Image.new('L',obj.size),obj.getchannel('A')))
   im.alpha_composite(ink,(x-ink.width//2,int(b*.86)-ink.height//2))
   text(im,x,int(.956*b),titles[sys],15)
   yy=int(.765*b);ImageDraw.Draw(im).line((x-7,yy,x,yy+6,x+7,yy),INK,2)
   save(app/str(w)/(sys+'.png'),im)



