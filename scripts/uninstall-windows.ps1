param([string]$App = "reins")
Remove-Item (Join-Path $env:LOCALAPPDATA "Programs\Reins") -Recurse -Force -ErrorAction SilentlyContinue
Remove-Item (Join-Path $env:APPDATA "Microsoft\Windows\Start Menu\Programs\Reins.lnk") -Force -ErrorAction SilentlyContinue
