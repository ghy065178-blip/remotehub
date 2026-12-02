param(
  [string]$InstallDir = "$env:LOCALAPPDATA\RemoteHub"
)

$ErrorActionPreference = "SilentlyContinue"
Stop-ScheduledTask -TaskName "RemoteHubAgent"
Unregister-ScheduledTask -TaskName "RemoteHubAgent" -Confirm:$false
Get-Process -Name "remotehub","remotehub-agent" | Stop-Process -Force

$ShortcutPath = Join-Path $env:APPDATA "Microsoft\Windows\Start Menu\Programs\RemoteHub.lnk"
if (Test-Path $ShortcutPath) { Remove-Item -Force $ShortcutPath }
if (Test-Path $InstallDir) { Remove-Item -Recurse -Force $InstallDir }

Write-Host "RemoteHub has been uninstalled."
