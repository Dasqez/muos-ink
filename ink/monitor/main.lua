local g=love.graphics
local utf8=require("utf8")
local root="/mnt/mmc/MUOS/application/Ink Index/"
local tmp="/tmp/ink41/"
local W,H,tall,top,bottom,scale,theme,hooks,mode,wall,ink,paper
local fonts,pics={},{}
local tab,pos,detail,confirm,offset=1,1,false,false,0
local pages={"Overview","Systems","Errors","Diagnostics","Downloads","Sound"}
local live,total,systems,errors,paused,running,lastBoot
local timer,notice,untilTime=0,"",0
local function read(path)
 local f=io.open(path,"rb")
 if not f then return "" end
 local s=f:read("*a"); f:close();return s
end
local function say(s)notice=s;untilTime=love.timer.getTime()+2 end
local function write(path,s)
 local f=io.open(path,"wb")
 if not f then say("Write failed");return false end
 local ok=f:write(s or "")
 if not f:close() or not ok then say("Write failed");return false end
 return true
end
local function fields(line)
 local a={}
 for s in (line.."\t"):gmatch("(.-)\t") do a[#a+1]=s end
 return a
end
local function refresh()
 live={"live","0","STARTING","UNKNOWN","false","NOT TESTED","-","","-","false","0"}
 total={"total",0,0,0,0,0,0};systems={};errors={}
 for l in read(tmp.."state"):gmatch("[^\r\n]+") do
  local a=fields(l)
  if a[1]=="live" and #a>=11 then live=a
  elseif a[1]=="total" and #a>=7 then total=a
  elseif a[1]=="system" and #a>=9 then systems[#systems+1]=a end
 end
 for l in read(root.."errors.tsv"):gmatch("[^\r\n]+") do
  local a=fields(l);if #a>=4 then errors[#errors+1]=a end
 end
 local f=io.open(root.."pause","rb");paused=f~=nil;if f then f:close() end
 lastBoot=tonumber(read(tmp.."startup"))
 running=math.abs(os.time()-(tonumber(live[2]) or 0))<20
 if tab==2 or tab==3 then pos=math.min(pos,math.max(1,tab==2 and #systems or #errors)) end
end
local function palette()
 local mono=mode==2 or (mode==0 and theme:lower():find("mono"))
 local name=mono and "Monochrome" or "Sage"
 wall=g.newImage(name..W.."x"..H..".png")
 ink={24/255,26/255,25/255}
 paper=mono and {.906,.906,.906} or {.616,.655,.635}
 if mode==3 then ink,paper={1,.79,.48},ink end
end
function love.load(a)
 W,H=640,480
 if a[1]=="720x720" then W,H=720,720 end
 love.window.setMode(W,H,{vsync=1})
 love.mouse.setVisible(false)
 tall=W==720;scale=tall and 1.15 or 1
 top=tall and 72 or 60; bottom=tall and 670 or 442
 theme=a[2] or "";hooks=a[3]=="1"
 mode=tonumber(read(root.."display")) or 0
 for _,n in ipairs({"cpu","sd","net","down"}) do pics[n]=g.newImage(n..".png") end
 palette();refresh()
end
local function font(n)
 n=math.floor(n*scale+.5)
 if not fonts[n] then fonts[n]=g.newFont("IBMPlexMono-Medium.ttf",n) end
 return fonts[n]
end
local function text(s,x,y,n,w,align,reverse)
 local f=font(n);s=tostring(s)
 if not utf8.len(s) then s=s:gsub("[\128-\255]","?") end
 if w and f:getWidth(s)>w then
  local cut=math.max(1,math.floor(w/f:getWidth("0"))-2)
  s=s:sub(1,(utf8.offset(s,cut+1) or #s+1)-1)..".."
  while f:getWidth(s)>w and #s>2 do s=s:sub(1,utf8.offset(s,-3)-1)..".." end
 end
 if align=="r" then x=x+w-f:getWidth(s) elseif align=="c" then x=x+(w-f:getWidth(s))/2 end
 g.setFont(f);g.setColor(reverse and paper or ink);g.print(s,math.floor(x+.5),math.floor(y-f:getHeight()/2+.5))
end
local function rule(y)g.setColor(ink);g.rectangle("fill",16,y,W-32,1)end
local function bar(x,y,w,h,done,all,rev)
 local c=rev and paper or ink
 g.setColor(c);g.setLineWidth(2);g.rectangle("line",x,y,w,h)
 local count=math.floor((w-6)/12)
 local step=(w-6)/count
 local fill=all>0 and done/all or 0
 for i=0,count-1 do
  local part=math.min(1,math.max(0,fill*count-i))
  if part>0 then g.rectangle("fill",math.floor(x+4+i*step),y+4,math.ceil((step-2)*part),h-8) end
 end
end
local accountOpen,qrImage,qrKey=false,nil,nil
local function accountCmd(cmd)
 local name="cmd-auth-"..os.time()..love.math.random(10000,99999)
 if write(tmp.."."..name,cmd) then os.rename(tmp.."."..name,tmp..name) end
end
local pinMode,pin,firstPin,digit,pinNote=nil,"","",0,""
local function sendPin(message)
 local ffi=require("ffi")
 if ffi.os~="Linux" then return false end
 if not ffi.sizeof("int") then return false end
 if not _G.inkSocketReady then
 ffi.cdef[[
 struct ink_addr { unsigned short family; char path[108]; };
 int socket(int,int,int);
 long sendto(int,const void *,unsigned long,int,const void *,unsigned int);
 int close(int);
 ]]
 _G.inkSocketReady=true
 end
 local addr=ffi.new("struct ink_addr")
 addr.family=1
 ffi.copy(addr.path,tmp.."vault.sock")
 local fd=ffi.C.socket(1,2,0)
 if fd<0 then return false end
 local n=ffi.C.sendto(fd,message,#message,64,addr,ffi.sizeof(addr))
 ffi.C.close(fd)
 return n==#message
end
local function resetPin(mode)
 pinMode,pin,firstPin,digit,pinNote=mode,"","",0,""
end
local function accountKey(k)
 local a=fields(read(tmp.."auth"))
 local mode=a[4] or "empty"
 if pinMode=="Forget" then
 if k=="x" then accountCmd("logout");resetPin() elseif k=="b" then resetPin() end
 return
 end
 if pinMode then
 if k=="b" then resetPin()
 elseif k=="left" or k=="up" then digit=(digit+9)%10
 elseif k=="right" or k=="down" then digit=(digit+1)%10
 elseif k=="x" then pin=pin:sub(1,-2)
 elseif k=="a" then
 pin=pin..digit;digit=0;pinNote=""
 if #pin==8 then
 if pinMode=="Create" then firstPin=pin;pin="";pinMode="Confirm"
 elseif pinMode=="Confirm" and firstPin~=pin then resetPin("Create");pinNote="PIN mismatch / try again"
 else
 local ok,sent=pcall(sendPin,(pinMode=="Confirm" and "S" or "U")..pin)
 resetPin()
 if not ok or not sent then pinNote="PIN service unavailable" end
 end
 end
 end
 return
 end
 if k=="b" then resetPin();accountOpen=false;qrImage=nil;qrKey=nil;accountCmd("unpair")
 elseif k=="a" and mode=="locked" then resetPin("Unlock")
 elseif k=="a" and mode=="empty" then resetPin();accountCmd("pair")
 elseif k=="y" and mode=="memory" then resetPin("Create")
 elseif k=="x" and mode~="empty" then resetPin("Forget") end
end
local function accountDraw()
 local a=fields(read(tmp.."auth"))
 local fp=a[3] or ""
 g.clear(paper);rule(top);rule(bottom)
 text("INK VAULT / ARCHIVE.ORG",16,top/2,20,W-32)
 local mode=a[4] or "empty"
 local footer="A New QR     B Close"
 local mid=math.floor((top+bottom)/2)
 if pinMode then
 if pinMode=="Forget" then
 text("Sign out and delete saved session?",16,mid,20,W-32,"c")
 footer="X Confirm     B Cancel"
 else
 text(pinMode.." / 8-digit PIN",16,mid-115,20,W-32,"c")
 text(string.rep("* ",#pin)..string.rep("_ ",8-#pin),16,mid-54,24,W-32,"c")
 for i=0,9 do
 local x=W/2+(i-5)*48
 g.setColor(ink);g.rectangle(i==digit and "fill" or "line",x+2,mid-6,44,48)
 text(i,x,mid+18,20,48,"c",i==digit)
 end
 text(pinNote~="" and pinNote or "LEFT / RIGHT to choose a digit",16,mid+94,16,W-32,"c")
 footer="A Enter digit     X Undo     B Cancel"
 end
 text(footer,16,(bottom+H)/2,15,W-32,"c")
 return
 end
 text(a[1]~="" and a[1] or "Waiting for service",16,top+24,18,W-32,"c")
 local cy=(top+bottom)/2-18
 if fp~="" then
 if qrKey~=fp then
 local b=read(tmp.."pair.png")
 if b~="" then qrImage=g.newImage(love.filesystem.newFileData(b,"pair.png"));qrKey=fp end end
 if qrImage then
 local size=qrImage:getWidth()
 g.setColor(1,1,1);g.draw(qrImage,math.floor((W-size)/2),math.floor(cy-size/2))
 end
 text("Check certificate SHA-256 before signing in",16,bottom-72,15,W-32,"c")
 for i=0,1 do text(fp:sub(1+i*32,32+i*32),16,bottom-46+i*22,16,W-32,"c") end
 else
 local line1,line2="Use a phone on the same trusted Wi-Fi.","After login press Y to save the session."
 if mode~="empty" then footer="X Sign out     B Close" end
 if mode=="memory" then
 line1,line2="Temporary session / lost at reboot","Save with an 8-digit PIN for up to 30 days."
 footer="Y Save session     X Sign out     B Close"
 elseif mode=="saved" then line1,line2="Encrypted session on SD1","Unlock with your PIN after a restart."
 elseif mode=="locked" or mode=="wait" then
 line1,line2="Encrypted session on SD1","Forgot PIN? X clears the saved session."
 if mode=="locked" then footer="A Unlock     X Forget     B Close" end
 elseif mode=="error" then line1,line2="Restart Ink Library.","" end
 text(pinNote~="" and pinNote or a[2] or "Open Ink Library to start service",16,cy-26,18,W-32,"c")
 text(line1,16,cy+23,15,W-32,"c")
 text(line2,16,cy+50,15,W-32,"c")
 end
 text(footer,16,(bottom+H)/2,15,W-32,"c")
end
local function pct(done,all)
 if tonumber(all)==0 then return "--" end
 return string.format("%.1f%%",math.floor(1000*done/all)/10)
end
local function middle(t)return math.floor(top+(bottom-top)*t)end
local sound=require("profiles")
local function soundPage()
 text("NAVIGATION SOUND",20,middle(.21),18)
 text("SYSTEM-WIDE",20,middle(.21),14,W-40,"r")
 for i,item in ipairs(sound.items) do
  local y=middle(.37+.17*(i-1))
  local selected=pos==i
  if selected then g.setColor(ink);g.rectangle("fill",16,y-22,W-32,44) end
  text(item[1],28,y,18,125,"l",selected)
  text(item[2],164,y,14,W-285,"l",selected)
  if i==sound.active then text(i==2 and not sound.supported(theme) and "OTHER" or "ACTIVE",20,y,14,W-48,"r",selected) end
 end
 rule(middle(.82))
 text("Up / Down to choose     Restart muOS after applying",16,middle(.91),14,W-32,"c")
end
local function icon(n,x,y)g.setColor(ink);g.draw(pics[n],x,y-12)end
local function overview()
 local all,complete=tonumber(total[3]),tonumber(total[6])
 local state=running and (paused and "PAUSED" or live[3]) or "NO SIGNAL"
 local y=middle(.19)
 for i,a in ipairs({{"cpu",running and "RUNNING" or "NO SIGNAL"},{"sd","SD2 "..live[4]},{"net",live[5]=="true" and "WI-FI ON" or "WI-FI OFF"}}) do
  local x=22+math.floor((i-1)*(W-32)/3)
  icon(a[1],x,y);text(a[2],x+30,y,14,(W-32)/3-31)
 end
 rule(middle(.265))
 text("AUTO SCRAPE",21,middle(.355),20)
 text(pct(complete,all),W-210,middle(.35),36,190,"r")
 bar(22,middle(.435),W-44,tall and 36 or 26,complete,all)
 for i,a in ipairs({{"ROMS",total[2]},{"BOX ART",total[4]},{"PREVIEWS",total[5]},{"COMPLETE",complete}}) do
  local span=(W-32)/4;local x=16+(i-1)*span
  text(a[1],x,middle(.58),13,span,"c")
  text(a[2],x,middle(.66),23,span,"c")
  if i>1 then g.setColor(ink);g.rectangle("fill",x,middle(.56),1,middle(.696)-middle(.56)) end
 end
 rule(middle(.735))
 icon("down",20,middle(.8));text(state,52,middle(.8),16,210)
 text("Missing "..(all-complete).."   Failed "..total[7],252,middle(.8),15,W-274,"r")
 local game=live[8]~="" and (live[8].." / "..live[9]) or "Last result / "..live[7]
 if not running then game="Check Diagnostics for service status" end
 if running and live[4]~="MOUNTED" then game="Check SD2 / ROMS and SD1 catalogue" end
 g.setColor(ink);g.rectangle("fill",16,middle(.865),W-32,bottom-middle(.865)-9)
 text(game,28,math.floor((middle(.865)+bottom-9)/2),17,W-56,nil,true)
end
local function listing(log)
 local list=log and errors or systems
 local n=tall and 10 or 7
 local start=math.floor((pos-1)/n)*n+1
 local y=middle(.185)
 text(log and "ERROR HISTORY" or "SYSTEM",22,y,14)
 if log then text(#list>0 and (pos.." / "..#list) or "0",W-180,y,14,156,"r")
 else
  for i,s in ipairs({"ROMS","BOX","PREV","FAIL","DONE"}) do text(s,W-460+85*(i-1),y,13,91,"r") end
 end
 rule(middle(.245))
 if #list==0 then text(log and "No errors recorded" or "No systems detected",0,middle(.55),21,W,"c");return end
 local height=math.floor((middle(.89)-middle(.25))/n)
 for i=start,math.min(start+n-1,#list) do
  local a=list[i];local rev=i==pos;local cy=middle(.25)+(i-start)*height+math.floor(height/2)
  if rev then g.setColor(ink);g.rectangle("fill",16,cy-math.floor(height/2),W-32,height) end
  if log then
   text(a[1],23,cy,13,113,nil,rev);text(a[3],141,cy,14,148,nil,rev);text(a[2].." / "..a[4],293,cy,15,W-320,nil,rev)
  else
   text(a[2],24,cy,16,130,nil,rev)
   for j,s in ipairs({a[3],a[5],a[6],a[8],pct(a[7],a[4])}) do text(s,W-460+85*(j-1),cy,15,91,"r",rev) end
  end
 end
 local a=list[pos]
 if log then text(confirm and "Retry all failed games?  A Confirm   B Cancel" or "Up / Down to browse    A Details    Start Retry all",18,middle(.94),14,W-36,"c")
 else text(a[9].."   /   "..a[7].." of "..a[4].." complete",18,middle(.94),15,W-36,"c") end
end
local function diagnostics()
 local stamp=tonumber(live[11]) or 0
 local rows={
 {"Ink Index 4.9.0",running and "RUNNING" or "NO HEARTBEAT"},
 {"User Hook Scripts",hooks and "ENABLED" or "OFF / UNKNOWN"},
 {"Startup hook this boot",lastBoot and os.date("%H:%M:%S",lastBoot) or "NOT SEEN"},
 {"Last SD2 scan",stamp>0 and os.date("%H:%M:%S",stamp) or "NONE"},
 {"Skyscraper engine",live[10]=="true" and "FOUND" or "NOT DETECTED"},
 {"ScreenScraper HTTPS",live[6]},
 {"Last result",live[7]},
 {"Display",({"Auto","Sage Ink","Mono Paper","Night"})[mode+1]}}
 for i,a in ipairs(rows) do
  local cy=middle(.165+(i-1)*.095)
  text(a[1],24,cy,16);text(a[2],W-280,cy,16,255,"r")
  rule(cy+math.floor((bottom-top)*.046))
 end
 text("A Test connection     Select Change display",16,middle(.94),15,W-32,"c")
end
local function errorInfo()
 local a=errors[pos];if not a then return end
 text(a[1].."   /   "..a[2],24,middle(.2),16)
 text(a[3]:upper(),24,middle(.32),23)
 local _,lines=font(16):getWrap(a[4],W-52)
 local count=tall and 10 or 6
 offset=math.min(offset,math.max(0,#lines-count))
 for i=1,count do if lines[i+offset] then text(lines[i+offset],24,middle(.45)+(i-1)*(tall and 26 or 24),16,W-48) end end
 text("Up / Down Scroll     B Return",20,middle(.935),14,W-40,"c")
end
function love.draw()
 if accountOpen then accountDraw();return end
 g.setColor(1,1,1)
 if mode~=3 then g.draw(wall) else g.clear(paper);text("muOS",17,top/2,23);rule(top);rule(bottom) end
 text("INK MONITOR",119,top/2,24,W-238,"c")
 text(os.date("%H:%M"),W-120,top/2,20,100,"r")
 local span=(W-32)/#pages
 for i,s in ipairs(pages) do
  local x=16+span*(i-1)
  if i==tab then g.setColor(ink);g.rectangle("fill",x,top+9,span,middle(.115)-top-9) end
  text(s:upper(),x,(top+9+middle(.115))/2,13,span,"c",i==tab)
 end
 if tab==6 then soundPage()
 elseif tab==5 then
  local i=0
  local ordered,history={},{}
  for row in read(tmp.."hub"):gmatch("[^\r\n]+") do
   local state=fields(row)[3]
   if #ordered==0 then ordered[1]=row
   elseif state=="Getting" or state=="Extracting" or state=="Verifying" then table.insert(ordered,2,row)
   elseif state=="Done" or state=="Cancelled" then table.insert(history,row)
   else table.insert(ordered,row) end
  end
  for k=#history,1,-1 do table.insert(ordered,history[k]) end
  for _,line in ipairs(ordered) do
   local a=fields(line)
   if i==0 then
    text(a[2] or a[1],16,middle(.19),15,W-32)
    text("Archive.org / "..(fields(read(tmp.."auth"))[1] or ""),16,middle(.28),14,W-32)
    rule(middle(.35))
   elseif i<=6 then
    local y=middle(.37+.09*i)
    text(a[2],18,y,14,W*.46)
    local label=({Getting="Downloading",Choose="Select ROM manually",Conflict="Conflict / RAR kept"})[a[3]]
    text((label and a[3]~="Getting") and label or ((label or a[3]).."  "..a[6]),W*.49,y,13,W*.48,"r")
   end
   i=i+1
  end
  if i<=1 then text(i==0 and "Service offline" or "Queue empty",16,middle(.61),18,W-32,"c") end
 elseif tab==1 then overview() elseif tab==4 then diagnostics() elseif detail then errorInfo() else listing(tab==3) end
 span=(W-32)/4
 local footer={tab==5 and "A Account" or "A Refresh","X Logs",paused and "Y Resume" or "Y Pause","B Back"}
 if tab==6 then footer[1]="A Apply" end
 if tab==4 then footer[1]="A Test" elseif tab==3 then footer[1]=confirm and "A Confirm" or "A Details" end
 if love.timer.getTime()<untilTime then text(notice,16,(bottom+H)/2,15,W-32,"c")
 else
  for i,s in ipairs(footer) do
   local x=math.floor(22+(i-1)*span);local y=math.floor((bottom+H)/2)
   g.setColor(ink);g.circle("fill",x+11,y,11);text(s:sub(1,1),x,y,15,22,"c",true);text(s:sub(3),x+29,y,15)
  end
 end
end
local function action(k)
 if accountOpen then accountKey(k);return end
 if tab==5 and k=="a" then accountOpen=true;return end
 if confirm then
  if k=="a" and write(tmp.."retry") then say(paused and "Retry queued / resume to start" or "Retry requested") end
  confirm=false;return
 end
 if detail then
  if k=="b" then detail=false elseif k=="up" then offset=math.max(0,offset-1) elseif k=="down" then offset=offset+1 end
  return
 end
 if k=="b" then love.event.quit()
 elseif k=="left" or k=="right" or k=="x" then
  tab=k=="x" and 3 or (tab-1+(k=="right" and 1 or -1))%#pages+1
  pos=tab==6 and sound.active or 1
  sound.play(theme,"option")
 elseif tab==6 and (k=="up" or k=="down") then
  pos=(pos-1+(k=="down" and 1 or -1))%#sound.items+1
  sound.play(theme,"navigate")
 elseif tab==6 and k=="a" then
  local ok,msg=sound.apply(pos,theme)
  say(msg);sound.play(theme,ok and "confirm" or "error")
 elseif k=="up" or k=="down" then
  local n=tab==2 and #systems or tab==3 and #errors or 0
  if n>0 then pos=(pos-1+(k=="down" and 1 or -1))%n+1 end
 elseif k=="start" and tab==3 and #errors>0 then confirm=true
 elseif k=="select" then mode=(mode+1)%4;palette();if write(root.."display",tostring(mode)) then say(({"Auto","Sage Ink","Mono Paper","Night"})[mode+1]) end
 elseif k=="a" then
  if tab==3 then detail=#errors>0;offset=0
  elseif tab==4 then if write(tmp.."test") then say("Connection test requested") end
  elseif write(tmp.."refresh") then say("Scan requested") end
 elseif k=="y" then
  if paused then if not os.remove(root.."pause") then say("Resume failed") end
  else write(root.."pause") end
  refresh()
 end
end
function love.gamepadpressed(j,k)action(({dpleft="left",dpright="right",dpup="up",dpdown="down",back="select",leftshoulder="left",rightshoulder="right"})[k] or k)end
function love.keypressed(k)action(({["return"]="a",escape="b",space="start",tab="select"})[k] or k)end
function love.update(dt)
 timer=timer+dt
 if timer>=1 then timer=0;if not detail and not confirm then refresh() end end
 love.timer.sleep(.04)
end
