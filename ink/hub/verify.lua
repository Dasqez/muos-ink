local out=love.filesystem.getSource().."/"
root=out;tmp=out;data=out
local loadUI,draw=love.load,love.draw
function love.errorhandler(s)
 write(out.."fail.txt",s..debug.traceback())
 return function()return 1 end
end
local index=1
local shots={"Systems","Games","Search","Downloads","History","Updater","Account","Pair","Vault","PIN","Saved"}
function love.load(a)
 write(out.."hub","Ready\t2 games online\tChecked\t2\nabc\tSample N64\tExtracting\t0\t0\tRAR\nx1\tExample\tLocked\t0\t0\tMultiple ROMs\nx2\tSample B\tConflict\t0\t0\tRAR kept\nxyz\tDemo\tDone\t0\t1024\tSaved\n")
 write(out.."games","abc\tNintendo 64\tSample N64\t131072\tWorld\tfalse\tN64\nxyz\tGame Boy Advance\tExample\t1024\tUS\ttrue\tGBA\n")
 write(out.."versions","Tools\tInk Tools\t4.3.0\tCurrent\n")
 loadUI(a)
 if not screen then tab=5;shots={"Monitor","Account","Pair","Vault","PIN","Saved"} end
end
function love.draw()
 if screen then screen=shots[index] end
 local view=shots[index]
 resetPin()
 accountOpen=view=="Account" or view=="Pair" or view=="Vault" or view=="PIN" or view=="Saved"
 if accountOpen then write(out.."auth","Signed out\tReady\t") end
 if shots[index]=="Pair" then write(out.."auth","QR / 175s\tScan\t"..string.rep("0123456789ABCDEF",4)) end
 if view=="Vault" or view=="PIN" then
 write(out.."auth","Vault locked\tEnter PIN to resume\t\tlocked")
 if view=="PIN" then accountKey("a");accountKey("right");accountKey("a");assert(pinMode=="Unlock" and #pin==1) end
 elseif view=="Saved" then write(out.."auth","Session / 28d 1h left\tSession saved\t\tsaved") end
 draw()
 g.captureScreenshot(function(im)
 write(out..theme..W..shots[index]..".png",im:encode("png"):getString())
 index=index+1
 if index>#shots then love.event.quit() end
 end)
end
