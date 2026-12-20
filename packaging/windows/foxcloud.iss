; FoxCloud's Windows installer, built per architecture by the Release workflow.
; The payload is dist/foxcloud-<version>-windows-<arch>/ with the signed executables
; and the tray's popup script and icons. Installs per user into
; %LOCALAPPDATA%\FoxCloud\bin, matching install.ps1; state, config and logs stay in
; %LOCALAPPDATA%\FoxCloud and %APPDATA%\FoxCloud and are kept on uninstall.

#ifndef AppVersion
  #define AppVersion "0.0.0"
#endif
#ifndef WinArch
  #define WinArch "amd64"
#endif
#ifndef ArchAllowed
  #define ArchAllowed "x64compatible"
#endif
#ifndef BinDir
  #define BinDir "dist\foxcloud-v" + AppVersion + "-windows-" + WinArch
#endif

[Setup]
; A fresh AppId so this uninstall entry does not collide with any other installer.
AppId={{7DC98A03-8736-481F-9E09-EA97F87EAC34}
AppName=FoxCloud
AppVersion={#AppVersion}
AppVerName=FoxCloud {#AppVersion}
AppPublisher=WentTheFox
AppPublisherURL=https://github.com/WentTheFox/FoxCloud
AppSupportURL=https://github.com/WentTheFox/FoxCloud/issues
AppUpdatesURL=https://github.com/WentTheFox/FoxCloud/releases
VersionInfoVersion={#AppVersion}
VersionInfoCompany=WentTheFox
VersionInfoDescription=FoxCloud {#AppVersion} installer
VersionInfoProductName=FoxCloud
DefaultDirName={localappdata}\FoxCloud\bin
DisableProgramGroupPage=yes
DefaultGroupName=FoxCloud
PrivilegesRequired=lowest
ArchitecturesAllowed={#ArchAllowed}
ArchitecturesInstallIn64BitMode={#ArchAllowed}
CloseApplications=no
SourceDir=..\..
OutputDir=dist
OutputBaseFilename=foxcloud-{#AppVersion}-windows-{#WinArch}-setup
SetupIconFile=internal\tray\icons\light-idle.ico
UninstallDisplayIcon={app}\foxcloud-tray.exe
Compression=lzma2
SolidCompression=yes
WizardStyle=modern

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"

[Files]
Source: "{#BinDir}\foxcloud.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#BinDir}\foxcloudd.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#BinDir}\foxcloud-tray.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#BinDir}\foxcloud-popup.ps1"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#BinDir}\icons\*.png"; DestDir: "{app}\icons"; Flags: ignoreversion
Source: "{#BinDir}\README.md"; DestDir: "{app}\docs"; Flags: ignoreversion
Source: "{#BinDir}\LICENSE"; DestDir: "{app}\docs"; Flags: ignoreversion
Source: "{#BinDir}\config.example.toml"; DestDir: "{app}\docs"; Flags: ignoreversion
Source: "packaging\windows\installer-actions.ps1"; DestDir: "{app}"; Flags: ignoreversion
Source: "packaging\windows\installer-actions.ps1"; DestDir: "{tmp}"; Flags: dontcopy

[Icons]
Name: "{group}\FoxCloud"; Filename: "{app}\foxcloud-tray.exe"; Comment: "FoxCloud tray icon"
Name: "{group}\Uninstall FoxCloud"; Filename: "{uninstallexe}"

[Run]
Filename: "{sys}\WindowsPowerShell\v1.0\powershell.exe"; Parameters: "-NoProfile -ExecutionPolicy Bypass -File ""{app}\installer-actions.ps1"" -Action install -InstallDir ""{app}"""; StatusMsg: "Registering the FoxCloud task and autostart..."; Flags: runhidden waituntilterminated
Filename: "{app}\foxcloud-tray.exe"; Description: "Start the FoxCloud tray icon"; Flags: nowait postinstall skipifsilent

[UninstallRun]
Filename: "{sys}\WindowsPowerShell\v1.0\powershell.exe"; Parameters: "-NoProfile -ExecutionPolicy Bypass -File ""{app}\installer-actions.ps1"" -Action uninstall -InstallDir ""{app}"""; Flags: runhidden waituntilterminated; RunOnceId: "UnregisterFoxCloud"

[Code]
function PrepareToInstall(var NeedsRestart: Boolean): String;
var
  ResultCode: Integer;
begin
  // Stop the daemon, tray and popup before Setup overwrites a running executable.
  // Extract a temporary copy of the helper, since the installed copy may not exist yet.
  ExtractTemporaryFile('installer-actions.ps1');
  if not Exec(ExpandConstant('{sys}\WindowsPowerShell\v1.0\powershell.exe'),
    '-NoProfile -ExecutionPolicy Bypass -File "' + ExpandConstant('{tmp}\installer-actions.ps1') + '" -Action stop -InstallDir "' + ExpandConstant('{app}') + '"',
    '', SW_HIDE, ewWaitUntilTerminated, ResultCode) or (ResultCode <> 0) then
  begin
    Result := 'Could not stop the running FoxCloud processes. Close FoxCloud and try again.';
    Exit;
  end;
  Result := '';
end;
