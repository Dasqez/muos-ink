function love.conf(t)
 t.version="11.5"
 t.identity="ink-monitor"
 t.window.title="Ink Monitor"
 t.modules.audio=t.identity:match("monitor$")~=nil
 t.modules.sound=t.modules.audio
 t.modules.physics=false
 t.modules.video=false
 t.window.vsync=1
end
