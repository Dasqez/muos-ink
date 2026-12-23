local notes=nil
local statuses={}
local data="/mnt/mmc/MUOS/InkData/"
local screen,previous,at,focus,filter,q,letter="Systems","Systems",1,1,1,"",1
local alphabet="ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789 -"
local games,groups,rows,head,jobs,versions,favs={},{},{},{},{},{},{}
local chosen,revision,lastpic,images,ask,region=nil,nil,"",{},nil,"All"
local filters={"All","Missing","Installed","Favorites","< 16 MB",">= 16 MB","Recent"}
local regions={"All"}
local function send(op,id)
 local path=tmp.."cmd-"..os.time().."-"..love.math.random(100000,999999)
 if write(tmp.."."..path:match("[^/]+$"),op.." "..(id or "")) then
 if not os.rename(tmp.."."..path:match("[^/]+$"),path) then say("Service unavailable") end end
end
local function list(s)
 local r={}
 for l in s:gmatch("[^\r\n]+") do r[#r+1]=fields(l) end
 return r
end
local function rebuild()
 rows={}
 local recent=read(data.."recent")
 for _,v in ipairs(games) do
 local n=tonumber(v[4]) or 0
 if (not chosen or chosen==v[2]) and (region=="All" or region==v[5]) and v[3]:upper():find(q,1,true) and
 (filter==1 or filter==2 and v[6]=="false" or filter==3 and v[6]=="true" or filter==4 and favs[v[1]] or filter==5 and n>0 and n<16777216 or filter==6 and n>=16777216 or filter==7 and recent:find(v[1],1,true)) then rows[#rows+1]=v end end
 if filter==7 then table.sort(rows,function(a,b)return recent:find(a[1])<recent:find(b[1]) end) end
end
local function poll()
 local rev=read(tmp.."revision")
 if rev~=revision then
 revision=rev;games=list(read(tmp.."games"));groups={};regions={"All"}
 local by,rs={},{}
 for _,v in ipairs(games) do
 local s=v[2];if not by[s] then by[s]={s,0,v[7]};groups[#groups+1]=by[s] end
 by[s][2]=by[s][2]+1
 if v[5]~="" and not rs[v[5]] then regions[#regions+1]=v[5];rs[v[5]]=true end
 end
 table.sort(groups,function(a,b)return a[1]<b[1]end)
 table.sort(games,function(a,b)return a[3]<b[3]end)
 focus=math.min(focus,math.max(1,#groups));rebuild()
 end
 jobs=list(read(tmp.."hub"));head=table.remove(jobs,1) or {"Starting","Starting","Starting"}
 for _,j in ipairs(jobs) do
  if statuses[j[1]] and statuses[j[1]]~=j[3] and (j[3]=="Done" or j[3]=="Error" or j[3]=="Conflict" or j[3]=="Choose") then say(j[3].." / "..j[2]) end
  statuses[j[1]]=j[3]
 end
 versions=list(read(data.."versions"))
end
local function size(n)
 n=tonumber(n) or 0
 return n<=0 and "--" or n<1048576 and math.ceil(n/1024).." KB" or string.format("%.1f MB",n/1048576)
end
local function items()
 if screen=="Games" then return rows elseif screen=="Updater" then return versions elseif screen=="Downloads" or screen=="History" then
 local r={}
 for _,v in ipairs(jobs) do if (v[3]=="Done" or v[3]=="Cancelled")== (screen=="History") then table.insert(r,1,v) end end
 return r end
 return {}
end
local loadUI=love.load
function love.load(a)
 loadUI(a)
 screen=a[4] or "Systems";previous=screen
 for k in read(data.."favorites"):gmatch("%w+") do favs[k]=true end
 poll()
 if screen=="Updater" then send("check") end
end
local function bezel(x,y,w,h,crt)
 for _,m in ipairs(crt and {5,12} or {5}) do
 local left,upper=math.floor(x-w/2)-m+1,math.floor(y-h/2)-m+1
 local a,b=math.ceil(w)+2*m-2,math.ceil(h)+2*m-2
 g.setLineWidth(2);g.setColor(0,0,0,.18)
 g.line(left+m,upper+b+2,left+a-m,upper+b+2,left+a+2,upper+b-m,left+a+2,upper+m)
 g.setColor(ink);g.rectangle("line",left,upper,a,b,m)
 end
end
local bounds=setmetatable({},{__mode="k"})
local function drawpic(file,x,y,w,h,external,crt)
 local im=images[file]
 if not im then
 local ok,v=pcall(function()
 if external then local b=read(file:sub(1,1)=="/" and file or data..file);if b=="" then return end
 local pixels=love.image.newImageData(love.filesystem.newFileData(b,"art.png"))
 local pic=g.newImage(pixels)
 local pw,ph=pixels:getDimensions()
 if not crt and pw<=2048 and ph<=2048 then
 local function measure(threshold)
 local l,t,r,d=pw,ph,-1,-1
 for j=0,ph-1 do for i=0,pw-1 do
 local _,_,_,alpha=pixels:getPixel(i,j)
 if alpha>threshold then l=math.min(l,i);t=math.min(t,j);r=math.max(r,i);d=math.max(d,j) end
 end end
 if r>=l then return {l,t,r+1-l,d+1-t} end
 end
 bounds[pic]=measure(229.5/255) or measure(0)
 end
 pixels:release()
 return pic end
 return g.newImage(file) end)
 if not ok or not v then return false end
 im=v;images[file]=im
 end
 local z=math.min(w/im:getWidth(),h/im:getHeight())
 local rect=bounds[im]
 if rect and not crt then
 local a,b=rect[3]*z,rect[4]*z
 bezel(x,y,a,b,false)
 rect.quad=rect.quad or g.newQuad(rect[1],rect[2],rect[3],rect[4],im:getDimensions())
 g.setColor(1,1,1)
 g.draw(im,rect.quad,math.floor(x-a/2),math.floor(y-b/2),0,z,z)
 return true
 elseif external then bezel(x,y,crt and w or im:getWidth()*z,crt and h or im:getHeight()*z,crt) end
 if file:match("^missing") then g.setColor(ink) else g.setColor(1,1,1) end
 g.draw(im,math.floor(x-im:getWidth()*z/2),math.floor(y-im:getHeight()*z/2),0,z,z);return true
end
local function mid(t)return math.floor(top+(bottom-top)*t)end
local function center(s,t,n)text(s,16,mid(t),n,W-32,"c")end
local function drawSystem(v,t,w)
 local prefix=(mode==2 or mode==0 and theme:lower():find("mono")) and "M" or "S"
 if not drawpic(prefix..v[3]..".png",W/2,mid(t),w,w*.6) then drawpic("glyph/inklibrary.png",W/2,mid(t),w,w*.55) end
end
local catalogue={GB="Nintendo Game Boy",GBC="Nintendo Game Boy Color",GBA="Nintendo Game Boy Advance",NES="Nintendo NES - Famicom",SNES="Nintendo SNES - SFC",N64="Nintendo N64",NDS="Nintendo DS",PS1="Sony Playstation",PSP="Sony Playstation Portable",MD="Sega Mega Drive - Genesis",DC="Sega Dreamcast",MAME="Arcade",NEOGEO="SNK Neo Geo",PICO8="PICO-8",PORTS="External - Ports",MCD="Sega Mega CD - Sega CD"}
local function drawList(r)
 local split=screen=="Games" and math.floor(W*.56) or W-16
 local pitch=tall and 36 or 29
 local count=math.floor((bottom-top-50)/pitch)
 local first=math.max(1,math.min(#r-count+1,at-math.floor(count/2)))
 for i=first,math.min(#r,first+count-1) do
 local v=r[i];local y=top+pitch*(i-first+.5)+5
 if i==at then g.setColor(ink);g.rectangle("fill",16,y-pitch/2,split-18,pitch) end
 local right=screen=="Games" and (favs[v[1]] and "*" or v[6]=="true" and "+" or "") or v[3]
 local width=screen=="Games" and 23 or 174
 text(v[2+(screen=="Games" and 1 or 0)],23,y,16,split-24-width,nil,i==at)
 if right=="Locked" then
 local x=split-90;g.setColor(i==at and paper or ink);g.setLineWidth(1.5)
 g.rectangle("line",x,y-2,12,9);g.arc("line","open",x+6,y-2,4,math.pi,2*math.pi)
 end
 text(right,split-width-9,y,14,width,"r",i==at)
 end
 if #r==0 then if screen=="Updater" then center(head[3] or head[1],.6,14) end;text(screen=="Games" and "No matches" or "No entries",16,mid(.38),18,split-16,"c");return end
 local v=r[at]
 if screen=="Games" then
 local x=split+12;local w=W-x-16
 for j,label in ipairs({"BOX ART","GAMEPLAY PREVIEW"})do
 local crt=j==2
 local y=mid(crt and .47 or .04)
 local cx=math.floor(x+w/2)
 local cy=mid(crt and .695 or .248)
 local h=crt and math.min(math.floor((w-32)*.75),tall and 216 or 120) or (tall and 202 or 118)
 local a=crt and h*4/3 or w-30
 g.setColor(ink);g.setLineWidth(1.5)
 g.line(x,y+21,x,y,x+w/2-#label*5,y);g.line(x+w,y+21,x+w,y,x+w/2+#label*5,y)
 text(label,x,y,13,w,"c")
 local localPath=catalogue[v[7]] and v[8] and v[8]~="" and not v[8]:find("/",1,true) and
 "/mnt/mmc/MUOS/info/catalogue/"..catalogue[v[7]]..(crt and "/preview/" or "/box/")..v[8]
 if not (localPath and drawpic(localPath,cx,cy,a,h,true,crt)) and not drawpic(v[1].."-"..(j-1)..".img",cx,cy,a,h,true,crt) then
 bezel(cx,cy,crt and a or h,h,crt)
 drawpic("missing"..(j-1)..".png",cx,cy,120,94)
 end
 end
 text(v[2].." / "..v[5].." / "..size(v[4]),x,mid(.946),13,w,"c")
 elseif screen=="Updater" then text(v[4],16,bottom-41,13,W-32)
 else
 bar(18,bottom-48,W-36,15,v[3]=="Done" and 1 or tonumber(v[4]),v[3]=="Done" and 1 or tonumber(v[5]))
 local detail=v[6].."  "..size(v[4]).." / "..size(v[5])
 if v[3]=="Choose" or v[3]=="Conflict" then detail=v[3].."  SD2/.ink/"..v[1]..".rar" end
 text(detail,16,bottom-17,14,W-32) end
end
function love.draw()
 if accountOpen then accountDraw();return end
 g.setColor(1,1,1)
 if mode~=3 then g.draw(wall) else g.clear(paper);text("muOS",17,top/2,23);rule(top);rule(bottom) end
 local r=items();at=math.min(at,math.max(1,#r))
 local title=screen=="Systems" and "INK LIBRARY" or screen:upper()
 if screen=="Games" then title=(q~="" and q or chosen or "ALL").." / "..filters[filter].." / "..region.." / "..#rows end
 text(title,111,top/2,17,W-215,"c");text(os.date("%H:%M"),W-110,top/2,18,94,"r")
 local help="A Open   X Search   Y Sync   START Queue   B Exit"
 if screen=="Systems" then
 if #groups>0 then
 local v=groups[focus];drawSystem(v,.29,tall and 420 or 310)
 center(v[1]:upper(),.59,25);center(v[2]..(v[2]==1 and " GAME" or " GAMES"),.665,15)
 if #groups>1 then local next=groups[focus%#groups+1];drawSystem(next,.81,tall and 123 or 95);center(next[1],.945,15) end
 text("<",40,mid(.32),29);text(">",W-60,mid(.32),29)
 end
 text(head[2],16,bottom-17,12,W/3)
 elseif screen=="Search" then
 center(q.."_",.12,24)
 for i=1,#alphabet do local x=W/2-200+(i-1)%10*40;local y=mid(.29+math.floor((i-1)/10)*.16)
 if i==letter then g.setColor(ink);g.rectangle("fill",x,y-18,38,36) end
 text(i==37 and "_" or alphabet:sub(i,i),x,y,22,38,"c",i==letter) end
 help="A Type    X Delete    START Find    B Back"
 else
 drawList(r)
 if screen=="Games" then
 text(at.."/"..#r.."  SELECT Random   START Queue",16,bottom-21,13,W*.55-16)
 help="A Get   Y Star   X Search   L/R Filter   < > Region   B Back"
 elseif screen=="Updater" then
 text(head[3],16,bottom-17,14,W-32)
 help="A Install   X Check   Y Restore   START Notes   B Exit"
 else help="A Pause/Retry   X Cancel   Y History   SELECT Account   B Back" end
 end
 if notes then
  g.setColor(paper);g.rectangle("fill",0,top+2,W,bottom-top-3)
  for i=1,math.floor((bottom-top-6)/25) do text(notes[1][notes[2]+i] or "",18,top+16+(i-1)*25,14,W-36) end
  help="UP / DOWN Scroll     B Back"
 end
 if ask then g.setColor(ink);g.rectangle("fill",16,mid(.4),W-32,74);text(ask[3],24,mid(.4)+23,16,W-48,"c",true);text("A Confirm    B Back",24,mid(.4)+52,15,W-48,"c",true) end
 text(love.timer.getTime()<untilTime and notice or help,12,(bottom+H)/2,14,W-24,"c")
end
