-- muOS 2612 navigation modes: disabled 0, global 1, active theme 2.
local config="/opt/muos/config/settings/general/"
local themes="/run/muos/storage/theme/"
local function number(key)
 local f=io.open(config..key,"r")
 if not f then return nil end
 local n=f:read("*n");f:close();return n
end
local function set(key,value)
 local path=config..key
 local temp=path..".ink-new"
 local f=io.open(temp,"w")
 if not f then return false end
 local ok=f:write(tostring(value))
 if not f:close() or not ok or not os.rename(temp,path) then
  os.remove(temp);return false
 end
 return true
end
local M={
 items={{"Default","muOS system sounds",1},{"Paper","Sage Ink / Monochrome Paper",2},{"Silent","No menu sounds or chime",0}},
 active=({[1]=1,[2]=2,[0]=3})[number("sound")] or 3
}
function M.supported(theme)
 return theme=="Sage Ink" or theme=="Monochrome Paper"
end
function M.apply(index,theme)
 if index==2 then
  if not M.supported(theme) then return false,"Select Sage Ink or Monochrome Paper first" end
  for _,cue in ipairs({"navigate","confirm","back","error","startup","option"}) do
   local f=io.open(themes..theme.."/sound/"..cue..".wav","rb")
   if not f then return false,"Missing Paper sound: "..cue end
   local header=f:read(12);f:close()
   if not header or header:sub(1,4)~="RIFF" or header:sub(9)~="WAVE" then return false,"Invalid sound: "..cue end
  end
 end
 local old=number("sound") or 0
 if not set("sound",M.items[index][3]) then return false,"Cannot save navigation sound" end
 if not set("chime",index==3 and 0 or 1) then
  if not set("sound",old) then return false,"Check muOS audio settings" end
  return false,"Cannot save startup chime"
 end
 M.active=index
 return true,M.items[index][1].." saved / Restart muOS"
end
local cache={}
function M.play(theme,cue)
 if M.active==3 or not love.audio then return end
 local dir="/opt/muos/share/media/sound/"
 if M.active==2 then
  if not M.supported(theme) then return end
  dir=themes..theme.."/sound/"
 end
 local name=cue..".wav"
 local path=dir..name
 -- A missing audio backend must never prevent access to Monitor.
 pcall(function()
  if not cache[path] then
   local f=io.open(path,"rb")
   if not f then return end
   local bytes=f:read("*a");f:close()
   cache[path]=love.audio.newSource(love.filesystem.newFileData(bytes,name),"static")
  end
  local src=cache[path]
  src:setVolume(math.max(0,math.min(100,number("soundvol") or 100))/100)
  src:stop();src:play()
 end)
end
return M
