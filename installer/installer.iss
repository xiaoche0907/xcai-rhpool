; RunningHub 反代网关 · Inno Setup 安装脚本
; 编译：ISCC.exe installer.iss

#define AppName "RunningHub 反代网关"
#define AppVersion "1.0.0"
#define AppPublisher "XCAI"
#define AppURL "https://github.com/xiaoche0907/xcai-rhpool"

[Setup]
AppId={{7B1C4E52-9F3A-4D6B-8C21-5A0E9D7B3F14}
AppName={#AppName}
AppVersion={#AppVersion}
AppVerName={#AppName} {#AppVersion}
AppPublisher={#AppPublisher}
AppPublisherURL={#AppURL}
AppSupportURL={#AppURL}/issues
AppUpdatesURL={#AppURL}/releases
VersionInfoVersion=1.0.0.0
VersionInfoProductName={#AppName}
VersionInfoProductVersion={#AppVersion}
VersionInfoDescription={#AppName} 安装程序
DefaultDirName={autopf}\RH2API
DefaultGroupName={#AppName}
DisableProgramGroupPage=yes
OutputDir=..\dist
OutputBaseFilename=RH2API-Setup-v{#AppVersion}
Compression=lzma2/ultra64
SolidCompression=yes
WizardStyle=modern
PrivilegesRequired=lowest
PrivilegesRequiredOverridesAllowed=dialog
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
UninstallDisplayName={#AppName}
UninstallDisplayIcon={app}\rh2api.exe
CloseApplications=no
SetupLogging=yes
MinVersion=10.0

[Languages]
Name: "chinesesimplified"; MessagesFile: "..\tools\InnoSetup\Languages\ChineseSimplified.isl"

[Tasks]
Name: "desktopicon"; Description: "创建桌面快捷方式"; GroupDescription: "附加任务："; Flags: unchecked
Name: "autostart"; Description: "开机自动启动"; GroupDescription: "附加任务："; Flags: unchecked

[Files]
Source: "..\build\stage\rh2api.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\build\stage\RH2API-Starter.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\build\stage\UserGuide-CN.txt"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\build\stage\web\dist\*"; DestDir: "{app}\web\dist"; Flags: ignoreversion recursesubdirs createallsubdirs

[Icons]
Name: "{autoprograms}\{#AppName}"; Filename: "{app}\RH2API-Starter.exe"; WorkingDir: "{app}"; Comment: "启动 {#AppName} 并打开控制台"
Name: "{autodesktop}\{#AppName}"; Filename: "{app}\RH2API-Starter.exe"; WorkingDir: "{app}"; Comment: "启动 {#AppName} 并打开控制台"; Tasks: desktopicon

[Registry]
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueType: string; ValueName: "RH2API"; ValueData: """{app}\RH2API-Starter.exe"" -silent"; Flags: uninsdeletevalue; Tasks: autostart

[Run]
Filename: "{app}\RH2API-Starter.exe"; Description: "立即启动 {#AppName}"; Flags: nowait postinstall skipifsilent

[UninstallRun]
Filename: "{sys}\taskkill.exe"; Parameters: "/IM rh2api.exe /F"; Flags: runhidden; RunOnceId: "StopServer"
Filename: "{sys}\taskkill.exe"; Parameters: "/IM RH2API-Starter.exe /F"; Flags: runhidden; RunOnceId: "StopStarter"

[UninstallDelete]
Type: filesandordirs; Name: "{app}\web"
Type: files; Name: "{app}\首次登录.txt"
Type: files; Name: "{app}\logs\*.log"

[Messages]
chinesesimplified.WelcomeLabel1=欢迎安装 [name]
chinesesimplified.WelcomeLabel2=安装程序将把 [name] 安装到你的电脑。%n%n建议关闭其他正在运行的程序后继续。