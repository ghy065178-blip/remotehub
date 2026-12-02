param(
  [string]$InstallDir = "$env:LOCALAPPDATA\RemoteHub",
  [string]$HubUrl = "",
  [string]$EnrollCode = "",
  [string]$DeviceName = $env:COMPUTERNAME,
  [switch]$AutoInstallUpstreams = $true,
  [switch]$SkipTailscale = $false
)

$ErrorActionPreference = "Stop"
$SourceDir = Split-Path -Parent $MyInvocation.MyCommand.Path

Write-Host "Installing RemoteHub to $InstallDir ..."
New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
Copy-Item -Force "$SourceDir\hub-api.exe" "$InstallDir\"
Copy-Item -Force "$SourceDir\remotehub-agent.exe" "$InstallDir\"
Copy-Item -Force "$SourceDir\remotehub.exe" "$InstallDir\"
Copy-Item -Force "$SourceDir\Start-RemoteHub.bat" "$InstallDir\"
Copy-Item -Force "$SourceDir\Stop-RemoteHub.bat" "$InstallDir\"
Copy-Item -Force "$SourceDir\uninstall.ps1" "$InstallDir\"
Copy-Item -Force "$SourceDir\NOTICE.md" "$InstallDir\"
Copy-Item -Force "$SourceDir\UPSTREAM_SETUP.md" "$InstallDir\"
if (Test-Path "$SourceDir\licenses") {
  Copy-Item -Recurse -Force "$SourceDir\licenses" "$InstallDir\licenses"
}

if ($AutoInstallUpstreams) {
  Write-Host "Auto-provisioning sidecar engines (RustDesk, Sunshine, Moonlight, Tailscale)..."
  $tsFlag = if ($SkipTailscale) { "-tailscale=false" } else { "-tailscale=true" }
  & (Join-Path $InstallDir "remotehub.exe") setup -role both $tsFlag -apply
}

# Create Start Menu shortcut
$StartMenu = Join-Path $env:APPDATA "Microsoft\Windows\Start Menu\Programs"
$ShortcutPath = Join-Path $StartMenu "RemoteHub.lnk"
$WshShell = New-Object -ComObject WScript.Shell
$Shortcut = $WshShell.CreateShortcut($ShortcutPath)
$Shortcut.TargetPath = Join-Path $InstallDir "Start-RemoteHub.bat"
$Shortcut.WorkingDirectory = $InstallDir
$Shortcut.Description = "RemoteHub 双栈原画高刷远程控制中心"
$Shortcut.Save()
Write-Host "Created Start Menu shortcut: $ShortcutPath"

if ($HubUrl -ne "" -and $EnrollCode -ne "") {
  $CfgDir = Join-Path $env:APPDATA "RemoteHub"
  New-Item -ItemType Directory -Force -Path $CfgDir | Out-Null
  $CfgPath = Join-Path $CfgDir "agent.json"
  & (Join-Path $InstallDir "remotehub-agent.exe") enroll -hub $HubUrl -code $EnrollCode -name $DeviceName -config $CfgPath

  $Action = New-ScheduledTaskAction -Execute (Join-Path $InstallDir "remotehub-agent.exe") -Argument "run -config `"$CfgPath`""
  $Trigger = New-ScheduledTaskTrigger -AtLogOn
  Register-ScheduledTask -TaskName "RemoteHubAgent" -Action $Action -Trigger $Trigger -Force | Out-Null
  Start-ScheduledTask -TaskName "RemoteHubAgent"
  Write-Host "Registered and started RemoteHubAgent logon task."
}

Write-Host "Done! Open Start Menu -> RemoteHub or run $InstallDir\Start-RemoteHub.bat"
