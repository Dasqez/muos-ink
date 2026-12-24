"""Editable technical drawings. Coordinates use a 240 by 144 design grid."""
from io import BytesIO
from PIL import Image,ImageDraw,ImageFont,ImageFilter,ImageOps
from pathlib import Path
import resvg_py
ROOT=Path(__file__).resolve().parent
FONT=str(ROOT/'IBMPlexMono-Medium.ttf')
INK='#181A19'
def path(p):return f'<path d="{p}"/>'
def rect(x,y,w,h,r=3):return f'<rect x="{x}" y="{y}" width="{w}" height="{h}" rx="{r}"/>'
def circle(x,y,r):return f'<circle cx="{x}" cy="{y}" r="{r}"/>'
def svg(shape,w=240,h=144,stroke=2.3):
 return f'<svg xmlns="http://www.w3.org/2000/svg" width="{w}" height="{h}" viewBox="0 0 {w} {h}"><g fill="none" stroke="{INK}" stroke-width="{stroke}" stroke-linecap="round" stroke-linejoin="round">{shape}</g></svg>'
def raster(code,size):
 return Image.open(BytesIO(resvg_py.svg_to_bytes(svg_string=code,zoom=3))).convert('RGBA').resize(size,Image.Resampling.LANCZOS)
def text(im,x,y,s,size=13,limit=500,color=INK):
 f=ImageFont.truetype(FONT,size)
 while f.getlength(s)>limit and size>10:
  size-=1;f=ImageFont.truetype(FONT,size)
 if f.getlength(s)>limit:
  while f.getlength(s+'...')>limit:s=s[:-1]
  s+='...'
 ImageDraw.Draw(im).text((x,y),s,font=f,anchor='mm',fill=color)
def paste(im,obj,x,y,shadow=False):
 pos=(int(x-obj.width/2),int(y-obj.height/2))
 if shadow:
  alpha=obj.getchannel('A').filter(ImageFilter.GaussianBlur(1)).point(lambda n:n*.18)
  im.paste((0,0,0,255),(pos[0]+2,pos[1]+3,pos[0]+2+obj.width,pos[1]+3+obj.height),alpha)
 im.paste(obj,pos,obj)

names=dict(zip("GB GBC GBA NES SNES N64 NDS PS1 PSP MD DC MAME NEOGEO PICO8 PORTS".split(),[
 'Nintendo Game Boy','Nintendo Game Boy Color','Nintendo Game Boy Advance','Nintendo NES - Famicom','Nintendo SNES - SFC','Nintendo N64','Nintendo DS','Sony Playstation','Sony Playstation Portable','Sega Mega Drive - Genesis','Sega Dreamcast','Arcade','SNK Neo Geo','PICO-8','External - Ports']))
titles=dict(zip("GB GBC GBA NES SNES N64 NDS PS1 PSP MD DC MAME NEOGEO PICO8 PORTS".split(),['GAME BOY','GAME BOY COLOR','GAME BOY ADVANCE','NES / FAMICOM','SUPER NINTENDO','NINTENDO 64','NINTENDO DS','PLAYSTATION','PLAYSTATION PORTABLE','MEGA DRIVE / GENESIS','DREAMCAST','ARCADE / MAME','NEO GEO','PICO-8','PORTS']))
aliases={'MD':['Genesis','Mega Drive'],'DC':['Dreamcast'],'MAME':['Arcade','MAME'],'NEOGEO':['Neo Geo'],'PS1':['PSX','PlayStation'],'PICO8':['PICO-8'],'PORTS':['Ports']}
names['MCD']='Sega Mega CD - Sega CD'
titles['MCD']='SEGA MEGA-CD'
aliases['MCD']=['Sega Mega-CD','Sega Mega CD','Mega CD','Mega-CD','Sega CD','SegaCD','MegaCD','MDCD','Sega Mega-CD - Sega CD','Sega - Mega-CD - Sega CD','Mega CD - Sega CD','Sega MegaCD','Sega-CD']
WIDTHS=(640,720,1024)
def pick(w,a,b,c):
 return a if w==640 else b if w==720 else c
def geometry(w):
 # Screen, header, footer, panel, list region, box media, screenshot media
 if w==640:return 480,60,36,380,56,11,(480,97,206,132),(480,284,184,138)
 if w==720:return 720,72,48,596,74,16,(540,152,282,236),(540,442,304,228)
 return 768,96,58,608,90,17,(768,150,288,211),(768,435,291,182)
I=INK
def wrap(s,x=0,y=0,a=0):
 return f'<g transform="translate({x} {y}) rotate({a})">{s}</g>'
def item(s,b=1.6,f='none'):
 return f'<{s} stroke-width="{b}" fill="{f}"/>'
def p(d,b=1.6,f='none'):return item(f'path d="{d}"',b,f)
def r(x,y,w,h,t=2,b=1.7,f='none'):return item(f'rect x="{x}" y="{y}" width="{w}" height="{h}" rx="{t}"',b,f)
def c(x,y,z,b=1.7,f='none'):return item(f'circle cx="{x}" cy="{y}" r="{z}"',b,f)
def dot(x,y,z=1):return c(x,y,z,0,I)
def label(x,y,s,z=6,col=I):
 return f'<text x="{x}" y="{y+z*.35}" font-family="IBM Plex Mono" font-weight="bold" font-size="{z}" text-anchor="middle" stroke="none" fill="{col}">{s}</text>'
def shell(d):
 return wrap(p(d,3.8,I),2,3)+p(d,2.7,B)
def body(x,y,w,h,t=5):
 return r(x+2,y+3,w,h,t,3.8,I)+r(x,y,w,h,t,2.7,B)
def key(x,y,z=7,s=''):
 return dot(x+.6,y+1.4,z+.9)+c(x,y,z,1.8,L)+label(x,y,s,z*1.1)
def pill(x,y,w=13,h=4,a=-25):
 return wrap(r(1,1,w,h,h/2,1.5,I)+r(0,0,w,h,h/2,1.4,L),x,y,a)
def cross(x,y,k=1):
 d='M-5 -14H5V-5H14V5H5V14H-5V5H-14V-5H-5Z'
 return wrap(f'<g transform="scale({k})">'+wrap(p(d,2,I),1,1.5)+p(d,2,L)+c(0,0,2.4,1.2)+''.join(wrap(p('M-2 -8H2L0 -11Z',.7,I),0,0,a) for a in range(0,360,90))+'</g>',x,y)
def vents(x,y,n=5,w=18,dy=4,a=-12):
 return wrap(''.join(r(0,i*dy,w,1.85,1,0,I) for i in range(n)),x,y,a)
def face(x,y,dist=13,z=5,s='XYAB'):
 return ''.join(key(x+dx,y+dy,z,t) for (dx,dy),t in zip([(0,-dist),(-dist,0),(dist,0),(0,dist)],s))
def lcd(x,y,w,h):
 return r(x,y,w,h,2,3,I)+r(x+1.5,y+1.5,w-2.5,h-2.5,1,0,D)
def draw(base,light,dark):
 global B,L,D
 B,L,D=base,light,dark
 S={}
 S['GBA']=shell('M6 94Q6 64 12 35Q10 30 18 21Q22 17 53 14Q63 9 73 9H165Q176 9 186 14Q216 16 222 22Q229 30 226 36Q232 63 232 94Q231 113 216 119L181 129Q164 136 119 136Q74 136 57 129L22 119Q6 114 6 94Z')+p('M53 14Q39 23 23 24Q14 25 12 35M186 14Q200 23 215 24Q224 25 226 36M14 33Q10 61 10 95Q10 111 27 117M224 33Q228 61 228 95Q228 111 211 117',2)+p('M65 36Q66 26 75 26Q119 20 163 26Q173 26 174 36L177 101Q177 113 165 116Q119 126 73 116Q61 113 61 101Z',2,D)+lcd(72,35,94,63)+r(104,14,30,6,3,1.6,L)+cross(36,61,1.04)+key(192,65,7,'B')+key(211,57,7,'A')+c(191,33,2.4)+pill(30,83,22,7,13)+pill(30,96,22,7,13)+c(47,90,3,1.3)+c(47,103,3,1.3)+vents(186,88,5,24,5,-15)
 for col in [False,True]:
  s=shell('M81 11Q119 1 157 11V128Q119 140 81 128Z') if col else shell('M82 7H156V114Q156 135 135 135H82Z')+p('M82 14H156M90 7V14M148 7V14')
  s+=r(87,16 if col else 19,64,49,6,1.6,D)+lcd(99,21 if col else 25,40,36)+dot(93,39,1.6)+cross(97,87,.8)+wrap(r(-8,-8,32,16,8,1.2,D)+wrap(key(0,0,5,'B'),0,0,27)+wrap(key(0,0,5,'A'),16,0,27),129,91,-27)
  if col:s+=pill(106,111,10,4,0)+pill(121,111,10,4,0)+''.join(dot(134+j*3,115+i*3,.83) for i in range(5) for j in range(6) if 1<i+j<8)
  else:s+=pill(99,114,11)+pill(114,114,11)+wrap(vents(0,0,6,13,3,0),128,117,-28)+p('M91 22H98M140 22H147',1)
  S['GBC' if col else 'GB']=s
 S['NDS']=body(34,5,170,61,6)+body(34,69,170,65,6)+r(39,10,160,50,5,1)+lcd(86,12,66,47)+lcd(86,79,66,47)+cross(56,96,.86)+face(181,95,12,4.7)+r(39,63,160,9,4,1.8,L)+p('M67 63V72M171 63V72M106 63V72M131 63V72')+pill(169,119,9,3,0)+pill(183,119,9,3,0)+''.join(dot(x+i*4,y,1.2) for x in [51,179] for i in range(3) for y in [32,37])+''.join(dot(x,15,2) for x in [46,191])
 S['PSP']=shell('M36 21H202Q234 23 234 72Q234 120 202 121H36Q4 120 4 72Q4 23 36 21Z')+p('M9 43Q19 27 37 27H201Q219 27 229 43M9 100Q20 116 38 116H200Q218 116 229 100')+lcd(54,31,130,74)+c(29,63,20,1.3,D)+cross(29,63,1.05)+c(209,63,20,1.3,D)+face(209,63,13,5.3,'△□○×')+key(30,99,9)+''.join(dot(x,y,.75) for x in [26,30,34] for y in [95,99,103])+''.join(pill(x,109,9,3,0) for x in [57,71,84,137,150,164])+p('M45 37h4M189 37h4M200 100h9',2)

 wire=p('M119 28Q117 14 125 6',3)
 S['NES']=wire+body(13,25,212,93,4)+r(19,31,200,81,2,1.8,D)+cross(54,73,1.36)+''.join(r(89,y,59,6,3,0,I) for y in (33,43,53,104))+r(88,75,61,24,4,2,B)+pill(95,83,18,6,0)+pill(121,83,18,6,0)+label(118,67,'SELECT START',7)+''.join(r(x,72,26,27,3,1.3,B)+key(x+13,85,10,t) for x,t in [(157,'B'),(187,'A')])
 S['SNES']=wire+r(42,22,55,12,6,2,L)+r(141,22,55,12,6,2,L)+shell('M61 26H177C212 26 232 49 232 78C232 119 188 146 152 119Q144 112 131 112H107Q94 112 86 119C50 146 6 119 6 78C6 49 26 26 61 26Z')+c(57,78,31,1.6,D)+cross(57,78,1.4)+c(181,78,40,1.5,D)+r(91,37,56,11,1,0,D)+pill(94,85,17,5,-36)+pill(117,85,17,5,-36)+label(118,96,'SELECT  START',6)
 for x,y,a,b in [(160,78,'Y','X'),(183,95,'B','A')]:
  S['SNES']+=wrap(r(-11,-11,48,22,11,1.4,B)+wrap(key(0,0,8,a),0,0,41)+wrap(key(0,0,8,b),26,0,41),x,y,-41)
 S['N64']=wire+shell('M18 45Q28 10 69 21Q118 32 169 21Q210 10 220 45Q236 86 224 123Q218 135 205 119L177 83Q169 74 152 79Q139 84 134 122Q131 135 119 135Q107 135 104 122Q99 84 86 79Q69 74 61 83L33 119Q20 135 14 123Q2 86 18 45Z')+p('M23 39Q32 17 61 21M177 21Q206 17 215 39M19 66Q15 94 22 114M219 66Q223 94 216 114')+cross(51,52,1.06)+key(119,48,5)+c(119,81,20,1.5,D)+p('M112 66H126L134 74V88L126 96H112L104 88V74Z',1.6)+key(119,79,10)+c(119,79,6,1)+c(119,79,3,1)+''.join(wrap(key(0,0,4.6)+p('M-2 1L0 -2L2 1Z',.5,I),x,y,a) for x,y,a in [(189,34,0),(177,46,-90),(201,46,90),(189,58,180)])+key(150,53,6,'B')+key(164,64,6,'A')
 S['PS1']=body(30,8,178,124,5)+p('M76 8V30M76 109V132M162 8V30M162 109V132M30 116H40M198 116H208')+c(119,70,53,2.4,L)+c(119,70,50.5,1.1)+p('M115 73V58L123 61Q131 64 126 69L122 68V64L120 63V75Z',.8,I)+p('M112 70L105 73L112 75M124 73L132 71L135 73L124 77',1.8)+key(53,109,12)+key(185,109,12)+key(49,83,5)+p('M53 103V108M49 105A6 6 0 1 0 57 105M181 110H189L185 105ZM181 113H189',1.4)+vents(38,24,10,20,4,0)+vents(180,24,10,20,4,0)+r(48,126,10,2,1,0,I)
 S['MD']=shell('M25 14Q25 9 32 9H206Q213 9 213 14V112L195 132H43L25 112Z')+vents(34,22,12,29,4,0)+vents(175,22,12,29,4,0)+p('M25 105H79M159 105H213M34 115H204M48 115V132M190 115V132')+c(119,62,54,2.3,B)+c(119,62,48,1.6,D)+r(75,52,88,17,4,1.6,B)+r(80,57,78,7,1,0,I)+label(119,37,'16-BIT',12)+r(39,81,26,10,2,1.8)+r(40,80,11,12,1,1.5,L)+key(184,87,9)+dot(197,75,2)+r(85,119,68,7,2,1.5)+r(130,120,14,5,1,0,I)
 S['DC']=body(44,7,150,128,11)+p('M44 92Q50 119 87 135M194 92Q188 119 151 135M50 10L78 25M188 10L160 25',2)+c(119,66,56,2.2,L)+c(119,66,52,1)+p('M119 51C128 43 133 58 122 60C104 63 104 38 122 37C145 36 148 67 124 70C108 72 97 63 97 50',2.4)+label(119,83,'Dreamcast',8)+key(63,103,10)+key(175,103,10)+p('M59 103H67M171 105H179L175 100Z')+r(114,125,10,6,2,1.5,D)
 S['MAME']=shell('M80 5H158L164 30L159 34V85L172 99V109H160V135H78V109H66V99L79 85V34L74 30Z')+p('M74 30H164M79 85H159M66 99H172M78 109H160M84 34V83M154 34V83',2)+r(84,10,70,15,2,1.4,D)+label(119,17,'ARCADE',10)+r(88,36,62,46,5,1.6,D)+r(93,40,52,37,6,2,B)+r(89,93,15,3,2,1,I)+p('M96 94L93 84',3)+key(93,82,5)+''.join(key(x,y,2.5) for x,y in [(131,94),(139,93),(147,92),(130,87),(138,86)])+r(104,112,30,20,2,1.4,D)+r(109,115,7,6,1)+r(122,115,7,6,1)+r(111,125,16,3,1,0,I)
 S['NEOGEO']=wire+shell('M20 24H218Q226 24 226 33L232 106Q232 121 217 121H21Q6 121 6 106L12 33Q12 24 20 24Z')+p('M11 107Q16 113 24 113H214Q222 113 227 107M17 35H39M168 35H220')+c(59,80,25,2,D)+c(59,80,18,1.5)+c(59,80,10,1.5)+r(54,55,10,27,4,2,L)+key(59,51,15)+pill(96,35,16,5,0)+pill(121,35,16,5,0)+label(117,49,'SELECT  START',6)+''.join(c(x,y,12,1.3,D)+key(x,y,9,t) for x,y,t in [(120,88,'A'),(145,76,'B'),(172,70,'C'),(199,70,'D')])
 S['PICO8']=shell('M70 7H168V25H162V34H168V133H70V34H76V25H70Z')+r(79,13,80,86,4,2,D)+r(85,19,68,73,2,1.4,B)+p('M114 28H124V41H137V51H124V64H114V51H101V41H114Z',2,I)+label(119,79,'PICO-8',12)+r(89,108,60,25,2,2,D)+''.join(r(x,114,3,17,0,0,I) for x in range(94,148,6))+c(79,111,3)+c(159,111,3)
 S['PORTS']=body(41,6,156,98,7)+r(50,14,138,76,6,2,D)+p('M58 25Q58 20 65 20Q119 16 173 20Q180 20 180 25V79Q180 84 173 84Q119 88 65 84Q58 84 58 79Z',2,B)+p('M75 36L92 50L75 64M102 64H128',4)+dot(183,97,2)+r(160,94,13,5,2)+body(35,108,168,26,3)+r(47,114,66,13,2)+r(53,118,54,3,1,0,I)+vents(129,114,4,28,4,0)+key(185,121,6)+dot(169,121,2)
 S['MCD']=body(7,26,224,99,8)+body(13,17,112,98,6)+c(69,60,37,2,D)+c(69,60,32,1.8,B)+r(38,48,62,9,2,2,I)+p('M45 52H93',1,L)+label(69,72,'16-BIT',10)+key(28,99,6)+r(43,98,31,5,1,1.8,D)+r(94,98,20,6,2,1.6,I)+c(177,74,45,2,D)+c(177,74,40,1.8,B)+c(177,74,32,1.2)+c(177,74,9,2,L)+c(177,74,4,1.6,I)+p('M154 65L142 60M156 61L146 54M199 85L210 90M197 89L206 96')+label(177,96,'MEGA-CD',7)+key(219,113,5)+''.join(p(f'M18 {y}h9M111 {y}h9',1.3) for y in range(28,49,4))
 return S

systems={name:draw(*colors) for name,colors in {
 'Sage Ink':('#abb5af','#bbc3bc','#939e97'),
 'Monochrome Paper':('#ededed','#fafafa','#cfcfcf')}.items()}
def rendering(k,size,theme):
 raw=svg(systems[theme][k])
 return Image.open(BytesIO(resvg_py.svg_to_bytes(svg_string=raw,zoom=4,font_files=[FONT]))).convert('RGBA').resize((size,round(size*.6)),Image.Resampling.LANCZOS)
def tile(w,sys,count=None,theme='Sage Ink'):
 h,head,foot,b,top,rows,cover,shot=geometry(w)
 im=frames(w)
 paste(im,rendering(sys,pick(w,68,88,109),theme),w//14,top//2,True)
 text(im,w*0.306,top//2,titles[sys],pick(w,18,20,29),w//2-w//7-18)
 ImageDraw.Draw(im).line((12,top-2,w//2-12,top-2),INK,2)
 return im
def frames(w):
 h,head,foot,b,top,rows,cover,shot=geometry(w)
 im=Image.new('RGBA',(w,b)); d=ImageDraw.Draw(im)
 for (x,y,a,k),label in [(cover,'BOX ART'),(shot,'GAMEPLAY PREVIEW')]:
  yy=y-k//2-16
  if label=='BOX ART':yy=pick(w,16,19,26)
  else:yy-=9
  for sign in (-1,1):
   edge=x+sign*(w//4-14)
   d.line([(edge,yy+22),(edge,yy+4),(edge-sign*4,yy),(x+sign*(len(label)*4+10),yy)],INK,2)
  text(im,x,yy,label,13)
 return im
def placeholder(preview):
 im=Image.new('RGBA',(120,94))
 shape=(rect(4,8,64,44,6)+rect(10,14,52,30,3)+path('M26 53V58H46V53M20 59H52M31 22L42 29L31 36Z') if preview else
        path('M14 6H53L59 12V64H13V6ZM19 7V20H52V7M24 7V15M29 7V15M34 7V15M39 7V15M44 7V15M49 7V15M31 54H41L36 59Z')+rect(19,26,34,22))
 im.alpha_composite(raster(svg(shape,72,72,2),(72,72)),(24,0))
 text(im,60,81,'NO PREVIEW' if preview else 'NO BOX ART',13)
 return im
def bezel(out,x,y,a,k,preview):
 d=ImageDraw.Draw(out)
 for m in ([5,12] if preview else [5]):
  l,t=x-a//2-m,y-k//2-m
  r,u=l+a+2*m-1,t+k+2*m-1
  d.rounded_rectangle((l+2,t+3,r+2,u+3),m,outline='#0000002e',width=2)
  d.rounded_rectangle((l,t,r,u),m,outline=INK,width=2)
def keys():
 for i in range(4):
  wave=['M16 9l6 6m-6 0l6-6','M15 9q3 3 0 6','M15 9q3 3 0 6M18 6q6 6 0 12','M14 10q2 2 0 4M16.5 7q5 5 0 10M19 4q6 8 0 16'][i]
  yield 'bar/volume_'+str(i),svg(path('M2 9H6L12 4V20L6 15H2Z'+wave),24,24,1.5)
  yield 'bar/bright_'+str(i),svg(circle(12,12,3+i*.6)+path('M12 2v3M12 19v3M2 12h3M19 12h3M5 5l2 2M17 17l2 2M5 19l2-2M17 7l2-2'),24,24,1.8)
 for k,d in {'inkindex':'M3 3h16l2 2v16H3ZM7 3v6h10V3M7 14h10v7M10 17h4','inkmonitor':'M2 4H22V18H2ZM5 11h3l2-5 4 10 2-5h3M12 18v3M7 21h10','devicelink':'M2 3h9v16H2ZM5 15h3M14 6h8v15h-8ZM16 17h4M5 9h14l-3-3M5 9l3 3'}.items():
  yield 'muxapp/'+k,svg(path(d),24,24,1.5)
 for kind,p in [('bluetooth',path('M6 6L17 17L11 22V2L17 7L6 18')),('network',path('M2 9Q12 0 22 9M5 12Q12 6 19 12M8 15Q12 12 16 15')+circle(12,19,1))]:
  for state in ['normal','active']:
   yield 'header/'+kind+'_'+state,svg(p+(path('M3 3L21 21') if state=='normal' else ''),24,24,1.8)
 for n in range(0,101,10):
  for charging in [False,True]:
   s=rect(1,6,20,12,2)+path('M23 10V14')
   for i in range((n+19)//20):s+=path(f'M{4+i*3.5} 9v6')
   if charging:s+=path('M8 3H16M12 1V5')
   yield 'header/capacity_'+('charging_' if charging else '')+str(n),svg(s,24,24,1.65)
 letters={'a':'M8 17L12 7L16 17M9 14H15','b':'M9 7H13Q18 9 13 12H9H13Q19 15 13 17H9Z','x':'M9 7L15 17M15 7L9 17','y':'M8 7L12 12L16 7M12 12V17','menu':'M7 8H17M7 12H17M7 16H17','start':'M10 7L17 12L10 17Z','select':'M8 10H16V15H8Z','ud':'M8 10L12 6L16 10M8 14L12 18L16 14','lr':'M10 8L6 12L10 16M14 8L18 12L14 16'}
 for k,v in letters.items():yield 'footer/'+k,svg(circle(12,12,10.5)+path(v),24,24,1.9)
def logo():
 s=rect(2,2,26,38)+rect(6,6,18,14,1)+path('M7 29H15M11 25V33M19 31h1M23 28h1')
 for i,letters in enumerate(['abcef','bcdef','abcdef','acdfg']):
  x=37+i*15
  for k,v in zip('abcdefg',['M2 0H10','M12 2V8','M12 12V18','M2 20H10','M0 12V18','M0 2V8','M2 10H10']):
   if k in letters:s+=f'<g transform="translate({x} 4)">'+path(v)+'</g>'
  if not i:s+=path('M43 6v6M43 16v8')
 return svg(s,98,42,2.1)
def panel(w,sys,box=None,preview=None,title='',meta='',count=None,theme='Sage Ink'):
 h,head,foot,b,top,rows,cover,shot=geometry(w)
 out=Image.new('RGBA',(w,b));out.alpha_composite(tile(w,sys,count,theme))
 for j,(pic,(x,y,a,k)) in enumerate([(box,cover),(preview,shot)]):
  if pic:
   with Image.open(pic) as raw:
    media=raw.convert('RGBA')
    if not j:
     alpha=media.getchannel('A')
     bounds=alpha.point(lambda v: 255 if v>=230 else 0).getbbox() or alpha.getbbox()
     if bounds:media=media.crop(bounds)
    media=ImageOps.contain(media,(a,k),Image.Resampling.LANCZOS)
   if not j:a,k=media.size
   paste(out,media,x,y)
  else:
   if not j:a=k=k
   paste(out,placeholder(j),x,y)
  bezel(out,x,y,a,k,j)
 return out



def icon(i,size,theme):
 B,L,D=('#abb5af','#bbc3bc','#939e97') if theme=='Sage Ink' else ('#ededed','#fafafa','#cfcfcf')
 def R(x,y,w,h,rad=4,f=L,b=2):return r(x,y,w,h,rad,b,f)
 def C(x,y,z,f=L,b=2):return c(x,y,z,b,f)
 def P(s,f='none',b=2):return p(s,b,f)
 def screws(x,y):return C(x,y,2.4,B,1.3)+P(f'M{x-1} {y+1}l2 -2',b=1)
 star=P('M60 49L66 61L80 63L70 73L72 87L60 80L48 87L50 73L40 63L54 61Z',L)
 disk=R(18,15,84,92,6,B,2.6)+R(27,15,66,34,2,D)+R(60,20,16,24,1,L)+R(29,60,62,47,3,L)+P('M37 70H83M37 80H83M37 90H70',b=1.5)
 wifi=''.join(P(f'M{60-a} {73-a}Q60 {73-2*a} {60+a} {73-a}',b=4) for a in [12,23,34])+C(60,73,3,I)
 if i==0:
  s=R(16,14,88,94,5,B,2.6)+R(25,14,70,10,2,D)+R(23,32,74,60,4,L)+P('M52 99H68L60 104Z',I,1)+screws(22,100)+screws(98,100)
  s+=C(60,62,25,B)+C(60,62,21,L,1)+P('M60 38v4M60 82v4M36 62h4M80 62h4')+P('M46 76L54 56L74 48L66 68Z',B)+P('M54 56L74 48L66 68Z',I)+C(60,62,3,L,1)
 elif i==1:
  s=P('M10 40V26Q10 21 15 21H44L53 31H102Q108 31 108 37V94H10Z',D,2.6)+R(19,34,80,40,2,L)+R(14,40,91,36,2,B)+P('M6 51Q6 46 12 46H108Q114 46 114 51L108 96Q108 100 102 100H18Q12 100 12 96Z',B,2.6)+star+P('M20 92H31M89 92H100',b=1.4)
 elif i==2:
  s=C(60,60,46,B,2.6)+C(60,60,39,L)+''.join(f'<g transform="rotate({j*30} 60 60)">'+P('M60 25v5')+'</g>' for j in range(12))+P('M60 36V60L77 70',b=4)+C(60,60,4,B)
 elif i==3:
  s=''.join(R(x,y,40,40,7,B,2.5) for x in [15,65] for y in [15,65])+P('M25 35H45M35 25V45M75 85H95',b=4)+C(85,35,10)+P('M24 94L35 75L46 94Z',L)
 elif i==4:s=C(60,60,47,B,2.6)+C(60,60,39,L)+C(60,39,4,I)+P('M53 54H60V83M52 83H68',b=6)
 elif i in [5,8]:
  s=R(12,16,96,88,7,B,2.6)+''.join(screws(x,y) for x in (20,100) for y in (24,96))
  for j,u in enumerate([44,73,54]):
   x=34+26*j;s+=R(x-2,30,4,60,2,D,1.4)+R(x-9,u-8,18,16,3,L)+P(f'M{x-5} {u}h10',b=2)
  s+=P('M17 39v42M103 39v42',b=1.3)
 elif i==6:s=C(60,60,46,B,2.6)+C(60,60,39,L)+P('M82 51A24 24 0 1 1 63 36L78 43M78 26V43H61',b=4)
 elif i==7:s=C(60,60,46,B,2.6)+C(60,60,39,L)+P('M47 40A25 25 0 1 0 73 40M60 30V56',b=5)
 elif i==9:s=R(10,18,100,75,5,B,2.6)+R(18,26,84,55,2,L)+P('M46 94L40 103H80L74 94M32 40H62M32 52H87M32 65H72',b=3)+C(47,40,5)+C(74,52,5)+C(59,65,5)+dot(94,87,2)
 elif i==10:s=R(10,80,100,20,5,B,2.6)+P('M17 80V52M103 80V52',b=4)+wifi+''.join(dot(j,90,2) for j in [22,30,38])+P('M75 90H98')
 elif i==11:s=R(15,18,90,86,6,B,2.6)+R(43,11,34,14,4,L)+C(60,49,14)+P('M33 87Q34 68 60 68Q86 68 87 87Z',L)
 elif i==12:s=P('M45 45V16M75 45V16M60 80V105',b=6)+P('M30 43H90V57Q90 82 60 82Q30 82 30 57Z',B,2.6)+R(24,38,72,10,3,L)+P('M64 52L51 64H61L56 75L71 60H61Z',I,1)
 elif i==13:s=P('M24 104V35L45 14H97V104Z',B,2.6)+R(32,47,57,49,3,L)+''.join(R(x,20,6,19,1,D,1.2) for x in range(47,90,9))+P('M43 59H78M43 70H66M43 81H57')
 else:s=disk
 return raster(svg(s,120,120),(size,size))
home='Explore Collection History Applications Information Configuration Reboot Shutdown'.split()
conf='General Customisation Connectivity Profiles Power Storage Backup'.split()
