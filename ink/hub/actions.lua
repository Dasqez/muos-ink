local back="Systems"
local function action(k)
 if accountOpen then accountKey(k);return end
 if not ask and (screen=="Downloads" or screen=="History") and k=="select" then accountOpen=true;return end
 if notes then
  if k=="b" then notes=nil elseif k=="down" then notes[2]=math.min(#notes[1]-1,notes[2]+1) elseif k=="up" then notes[2]=math.max(0,notes[2]-1) end
  return
 end
 if ask then if k=="a" then send(ask[1],ask[2]) end;ask=nil;return end
 local r=items();local v=r[at]
 local dir=(k=="down" or k=="right" or k=="rightshoulder") and 1 or -1
 if screen=="Search" then
 if k=="a" then q=q..alphabet:sub(letter,letter)
 elseif k=="x" then q=q:sub(1,-2)
 elseif k=="start" or k=="b" then screen="Games";chosen=nil;filter=1;region="All";at=1;rebuild()
 else letter=(letter-1+dir*((k=="up" or k=="down") and 10 or 1))%#alphabet+1 end
 elseif k=="b" then
 if screen=="Games" then screen="Systems"
 elseif screen=="History" then screen="Downloads"
 elseif screen=="Downloads" and previous~="Downloads" then screen=back
 else love.event.quit() end;at=1
 elseif k=="x" and (screen=="Systems" or screen=="Games") then screen="Search";q=""
 elseif k=="start" and (screen=="Games" or screen=="Systems") then back=screen;screen="Downloads";at=1
 elseif screen=="Systems" then
 if k=="y" then send("sync");say("Sync requested")
 elseif #groups>0 then
 if k=="a" then chosen=groups[focus][1];q="";filter=1;region="All";screen="Games";at=1;rebuild()
 else focus=(focus-1+dir)%#groups+1 end end
 elseif k=="up" or k=="down" then at=(at-1+dir)%math.max(1,#r)+1
 elseif screen=="Games" then
 if k=="leftshoulder" or k=="rightshoulder" then filter=(filter-1+dir)%#filters+1;at=1;rebuild()
 elseif k=="left" or k=="right" then for i,s in ipairs(regions) do if region==s then region=regions[(i-1+dir)%#regions+1];break end end;at=1;rebuild()
 elseif k=="select" and v then at=love.math.random(#r)
 elseif k=="y" and v then favs[v[1]]=not favs[v[1]];local s="";for id,on in pairs(favs) do if on then s=s..id.."\n" end end;write(data.."favorites",s);rebuild()
 elseif k=="a" and v then send("add",v[1]);say("Queue requested / START to view")
 write(data.."recent",v[1].."\n"..read(data.."recent"):gsub(v[1].."\n",""):sub(1,21*49)) end
 elseif screen=="Updater" then
 if k=="start" and v then local _,lines=font(14):getWrap(v[4],W-40);notes={lines,0}
 elseif k=="x" then send("check")
 elseif k=="y" then ask={"restore","","Restore last backup and reboot manually?"}
 elseif k=="a" and v then ask={"install",v[1],"Install "..v[2].." "..v[3].."?"} end
 elseif k=="y" then screen=screen=="History" and "Downloads" or "History";at=1
 elseif screen=="Downloads" and v then
 if k=="a" and v[3]=="Locked" then accountOpen=true
 elseif k=="x" then ask={"cancel",v[1],"Cancel "..v[2].."?"}
 elseif k=="a" then send((v[3]=="Paused" or v[3]=="Retry" or v[3]=="Error" or v[3]=="Choose" or v[3]=="Conflict") and "resume" or "pause",v[1]) end end
end
function love.gamepadpressed(j,k)action(({dpleft="left",dpright="right",dpup="up",dpdown="down",back="select"})[k] or k)end
function love.keypressed(k)action(({["return"]="a",escape="b",space="start",tab="select",l="leftshoulder",r="rightshoulder"})[k] or k)end
function love.update(dt)
 timer=timer+dt
 if timer>=.55 then timer=0;poll()
 local v=screen=="Games" and rows[at]
 if v and lastpic~=v[1] then lastpic=v[1];images={};send("art",v[1]) end end
 love.timer.sleep(.035)
end
