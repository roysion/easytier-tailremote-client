#define MyAppName "EasyTier Remote"
#define MyAppVersion GetEnv("ETR_VERSION")
#define MyAppPublisher "roysion"
#define MyAppExeName "etr-client.exe"
#define Root GetEnv("GITHUB_WORKSPACE")

[Setup]
AppId={{7B3C2E1A-9D4F-4A6B-8C2E-1F5A6B7C8D9E}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
AppPublisher={#MyAppPublisher}
DefaultDirName={autopf}\EasyTierRemote
DefaultGroupName={#MyAppName}
OutputDir=dist\windows-amd64\out
OutputBaseFilename=easytier-tailremote-client-windows-amd64-setup
Compression=lzma2
SolidCompression=yes
ArchitecturesAllowed=x64
ArchitecturesInstallIn64BitMode=x64
PrivilegesRequired=admin
WizardStyle=modern

[Files]
Source: "{#Root}\dist\windows-amd64\bin\*"; DestDir: "{app}"; Flags: ignoreversion recursesubdirs createallsubdirs
Source: "{#Root}\LICENSE"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#Root}\THIRD_PARTY_NOTICES.md"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#Root}\README.md"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{group}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"
Name: "{autodesktop}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"

[Run]
Filename: "{app}\{#MyAppExeName}"; Description: "运行 {#MyAppName}"; Flags: nowait postinstall skipifsilent
