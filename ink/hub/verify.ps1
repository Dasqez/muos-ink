param($Love,$Dir)
$ErrorActionPreference='Stop'
$exe=(Resolve-Path $Love).Path
foreach ($name in 'Library','Monitor'){
$path=(Resolve-Path "$Dir/MUOS/application/Ink $name").Path
$lua=Join-Path $path 'main.lua'
$original=[IO.File]::ReadAllText($lua)
$extra=[IO.File]::ReadAllText("$PSScriptRoot/verify.lua")
try{
[IO.File]::WriteAllText($lua,$original+[char]10+$extra)
foreach($theme in 'Sage','Monochrome'){
foreach($size in '640x480','720x720'){
$p=Start-Process -FilePath $exe -WorkingDirectory $path -ArgumentList @('.',$size,$theme,'1') -WindowStyle Hidden -PassThru
if(!$p.WaitForExit(12000)){throw "Timeout $name"}
if($p.ExitCode){Get-Content "$path/fail.txt";throw "love failed"}
}}
(Get-ChildItem "$path/*[07]*.png").Count
}finally{[IO.File]::WriteAllText($lua,$original)}
}
