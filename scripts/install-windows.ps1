param([string]$App = "reins")
$dir = Join-Path $env:LOCALAPPDATA "Programs\Reins"
New-Item -ItemType Directory -Force -Path $dir | Out-Null
$exe = Get-ChildItem (Join-Path $PSScriptRoot "..\dist") -Recurse -Include "Reins.exe","reins.exe" | Select-Object -First 1 -ExpandProperty FullName
if (-not $exe) {
  Write-Error "missing built Reins.exe in dist/"
  exit 1
}
$dest = Join-Path $dir "Reins.exe"
Copy-Item $exe $dest -Force
$ws = New-Object -ComObject WScript.Shell
$lnk = $ws.CreateShortcut([IO.Path]::Combine($env:APPDATA, "Microsoft\Windows\Start Menu\Programs\Reins.lnk"))
$lnk.TargetPath = $dest
$lnk.Save()
Write-Host "installed Reins -> $dir"
