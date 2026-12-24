"""Run Monitor's real Lua input and draw callbacks against a temporary muOS tree."""
from pathlib import Path
from tempfile import TemporaryDirectory
from lupa.lua54 import LuaRuntime

monitor = Path(__file__).parent / "monitor"
for theme in ("Sage Ink", "Monochrome Paper"):
    for size in ("640x480", "720x720"):
        with TemporaryDirectory() as tmp:
            config = Path(tmp)
            (config / "sound").write_text("1")
            vm = LuaRuntime()
            # POSIX rename replaces an existing destination on the handheld.
            def replace(src,dest):
                Path(src).replace(dest)
                return True
            vm.globals().os.rename = replace
            vm.execute("""
                local function noop() end
                local font={getWidth=function(_,s) return #s*8 end,getHeight=function() return 16 end}
                love={window={setMode=noop},mouse={setVisible=noop},
                  timer={getTime=function() return 1 end,sleep=noop},
                  graphics={setFont=noop,setColor=noop,draw=noop,rectangle=noop,
                    print=noop,circle=noop,newImage=noop,newFont=function() return font end}}
            """)
            src = (monitor / "profiles.lua").read_text().replace("/opt/muos/config/settings/general/",config.as_posix()+"/")
            src = src.replace("/run/muos/storage/theme/",(monitor.parents[1]/"theme/build/themes").resolve().as_posix()+"/")
            vm.execute("package.preload.profiles=function()\n"+src+"\nend")
            vm.execute((monitor / "main.lua").read_text())
            love = vm.globals().love
            love.load(vm.table_from([size,theme,"1"]))
            press = lambda key: love.gamepadpressed(None,key)
            press("leftshoulder")
            for key,mode,chime in [("dpdown",2,1),("dpdown",0,0),("dpdown",1,1)]:
                press(key)
                love.update(1.2)
                love.draw()
                press("a")
                assert (config/"sound").read_text()==str(mode)
                assert (config/"chime").read_text()==str(chime)
                assert vm.execute("return package.preload.profiles().active")=={2:2,0:3,1:1}[mode]
            assert not vm.execute("return require('profiles').apply(2,'Other')")[0]
            vm.execute("local open=io.open;io.open=function(p,m) if not p:match('back.wav$') then return open(p,m) end end")
            press("dpdown")
            press("a")
            assert (config/"sound").read_text()=="1"
            print(theme,size,"OK")
