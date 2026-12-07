; Inno Setup script for Gundil Network on Windows x64.
; Build: iscc /DAppVersion=0.2.0 /DSourceDir=<bundle with gundil.exe, gundild.exe, wintun.dll> gundil.iss

#ifndef AppVersion
  #define AppVersion "0.0.0"
#endif

[Setup]
AppId={{6C1E3E2B-3B5E-4C55-9A3B-6F4D9E0A1D21}
AppName=Gundil Network
AppVersion={#AppVersion}
AppPublisher=Gundil Network
DefaultDirName={autopf}\Gundil
DefaultGroupName=Gundil Network
OutputBaseFilename=Gundil-Network-{#AppVersion}-Setup
OutputDir=..\..\dist
SetupIconFile=gundil.ico
UninstallDisplayIcon={app}\gundil.exe
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
PrivilegesRequired=admin
Compression=lzma2
SolidCompression=yes
WizardStyle=modern

[Files]
Source: "{#SourceDir}\*"; DestDir: "{app}"; Flags: recursesubdirs ignoreversion

[Icons]
Name: "{group}\Gundil Network"; Filename: "{app}\gundil.exe"
Name: "{autodesktop}\Gundil Network"; Filename: "{app}\gundil.exe"; Tasks: desktopicon

[Tasks]
Name: "desktopicon"; Description: "Create a desktop icon"; Flags: unchecked

[Run]
Filename: "{sys}\sc.exe"; Parameters: "stop Gundil"; Flags: runhidden; StatusMsg: "Stopping old service..."
Filename: "{sys}\sc.exe"; Parameters: "delete Gundil"; Flags: runhidden
Filename: "{sys}\sc.exe"; Parameters: "create Gundil binPath= ""{app}\gundild.exe"" start= auto DisplayName= ""Gundil Network"""; Flags: runhidden; StatusMsg: "Installing service..."
Filename: "{sys}\sc.exe"; Parameters: "failure Gundil reset= 60 actions= restart/3000"; Flags: runhidden
Filename: "{sys}\sc.exe"; Parameters: "start Gundil"; Flags: runhidden; StatusMsg: "Starting service..."
Filename: "{app}\gundil.exe"; Description: "Open Gundil Network"; Flags: postinstall nowait skipifsilent

[UninstallRun]
Filename: "{sys}\sc.exe"; Parameters: "stop Gundil"; Flags: runhidden; RunOnceId: "StopSvc"
Filename: "{sys}\sc.exe"; Parameters: "delete Gundil"; Flags: runhidden; RunOnceId: "DelSvc"

[Code]
// Stop the running service before files are replaced during an upgrade.
function PrepareToInstall(var NeedsRestart: Boolean): String;
var
  R: Integer;
begin
  Exec(ExpandConstant('{sys}\sc.exe'), 'stop Gundil', '', SW_HIDE, ewWaitUntilTerminated, R);
  Sleep(2000);
  Result := '';
end;
