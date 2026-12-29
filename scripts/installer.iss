; Bấm Đỡ Ver 2 Windows Installer Script (Inno Setup 6+)
#define MyAppName "Bấm Đỡ"
#define MyAppVersion "2.0.0"
#define MyAppPublisher "huythuanmkt"
#define MyAppExeName "BamDo.exe"

[Setup]
AppId={{7E8B4F21-9A63-4C5E-8B10-6C2A39D8F412}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
AppPublisher={#MyAppPublisher}
DefaultDirName={localappdata}\Programs\BamDo
DefaultGroupName={#MyAppName}
OutputDir=..\dist\release
OutputBaseFilename=BamDo-Setup-v{#MyAppVersion}
SetupIconFile=..\cmd\deckhop\DeckHop.ico
Compression=lzma2/max
SolidCompression=yes
WizardStyle=modern
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"

[Tasks]
Name: "desktopicon"; Description: "Create a desktop shortcut"; GroupDescription: "Additional icons:"
Name: "startup"; Description: "Start Bấm Đỡ automatically with Windows (tray mode)"; GroupDescription: "Startup:"

[Files]
Source: "..\dist\BamDo.exe"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{group}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"
Name: "{autodesktop}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"; Tasks: desktopicon

[Registry]
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueType: string; ValueName: "BamDo"; ValueData: """{app}\{#MyAppExeName}"" --background"; Flags: uninsdeletevalue; Tasks: startup

[Run]
Filename: "{app}\{#MyAppExeName}"; Description: "Launch Bấm Đỡ Studio"; Flags: nowait postinstall skipifsilent
