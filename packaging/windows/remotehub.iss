; RemoteHub Inno Setup Installer Script (built on Windows CI with ISCC)
#ifndef MyAppVersion
  #define MyAppVersion "0.1.0"
#endif

[Setup]
AppId={{7B616C6D-9B0D-4F17-9A56-7F3F7A9C1201}
AppName=RemoteHub
AppVersion={#MyAppVersion}
AppPublisher=RemoteHub Project
DefaultDirName={localappdata}\RemoteHub
DefaultGroupName=RemoteHub
OutputBaseFilename=RemoteHub-Setup-windows-amd64
Compression=lzma
SolidCompression=yes
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"

[Files]
Source: "..\..\dist\staging-windows-amd64\hub-api.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\dist\staging-windows-amd64\remotehub-agent.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\dist\staging-windows-amd64\remotehub.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\dist\staging-windows-amd64\Start-RemoteHub.bat"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\dist\staging-windows-amd64\Stop-RemoteHub.bat"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\dist\staging-windows-amd64\install.ps1"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\dist\staging-windows-amd64\uninstall.ps1"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\dist\staging-windows-amd64\NOTICE.md"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\dist\staging-windows-amd64\UPSTREAM_SETUP.md"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\dist\staging-windows-amd64\agent.json.example"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\dist\staging-windows-amd64\licenses\*"; DestDir: "{app}\licenses"; Flags: ignoreversion recursesubdirs createallsubdirs

[Icons]
Name: "{group}\RemoteHub 控制台"; Filename: "{app}\Start-RemoteHub.bat"
Name: "{commondesktop}\RemoteHub"; Filename: "{app}\Start-RemoteHub.bat"; Tasks: desktopicon

[Tasks]
Name: "desktopicon"; Description: "Create a desktop shortcut"; GroupDescription: "Additional icons:"
Name: "autoprovision"; Description: "Auto-install RustDesk + Sunshine + Moonlight + Tailscale via winget (recommended)"; GroupDescription: "Sidecar Engines:"

[Run]
Filename: "{app}\remotehub.exe"; Parameters: "setup -role both -tailscale=true -apply"; Description: "Provision RustDesk, Sunshine, Moonlight, and Tailscale"; Tasks: autoprovision; Flags: runhidden waituntilterminated
Filename: "{app}\Start-RemoteHub.bat"; Description: "Launch RemoteHub Console"; Flags: nowait postinstall skipifsilent
