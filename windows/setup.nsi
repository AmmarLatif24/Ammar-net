Unicode true
!include "x64.nsh"
!include "LogicLib.nsh"
!define ARP "Software\Microsoft\Windows\CurrentVersion\Uninstall\Ammar-net"
Name "Ammar-net"
OutFile "Ammar-net-Setup-x64.exe"
RequestExecutionLevel admin
Icon "..\assets\Ammar-net.ico"
UninstallIcon "..\assets\Ammar-net.ico"
SetCompressor /SOLID lzma
Page components
Page instfiles
UninstPage uninstConfirm
UninstPage instfiles
Function .onInit
  ${IfNot} ${RunningX64}
    MessageBox MB_ICONSTOP "This package requires 64-bit Windows."
    Abort
  ${EndIf}
FunctionEnd
Section "Ammar-net 1.8.1"
  SectionIn RO
  SetShellVarContext all
  SetRegView 64
  StrCpy $INSTDIR "$PROGRAMFILES64\Ammar-net"
  SetOutPath "$INSTDIR"
  File /oname=Ammar-net-SetupCheck.exe "payload\Ammar-net-tray.exe"
  ClearErrors
  ExecWait '"$INSTDIR\Ammar-net-SetupCheck.exe" authorize-setup' $0
  IfErrors authFailed
  StrCmp $0 0 authPassed authFailed
  authFailed:
    Delete "$INSTDIR\Ammar-net-SetupCheck.exe"
    MessageBox MB_ICONEXCLAMATION "Setup was cancelled or could not verify the app password. If Windows blocked a file, check Windows Security Protection history." /SD IDOK
    SetErrorLevel 1
    Abort
  authPassed:
  Delete "$INSTDIR\Ammar-net-SetupCheck.exe"
  IfFileExists "$INSTDIR\Ammar-net.exe" 0 installFiles
    ExecWait '"$INSTDIR\Ammar-net.exe" quit' $0
    StrCmp $0 0 +3
    MessageBox MB_ICONEXCLAMATION "Quit Ammar-net from the tray before updating." /SD IDOK
    Abort
    Sleep 1200
  installFiles:
  SetOutPath "$INSTDIR"
  File "payload\Ammar-net.exe"
  File "payload\Ammar-net-tray.exe"
  File "payload\wintun.dll"
  File "payload\wintun-LICENSE.txt"
  File "..\assets\Ammar-net.ico"
  File "..\LICENSE"
  File "..\THIRD-PARTY-NOTICES.md"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  CreateShortcut "$DESKTOP\Ammar-net.lnk" "$INSTDIR\Ammar-net-tray.exe" "" "$INSTDIR\Ammar-net.ico"
  CreateShortcut "$SMPROGRAMS\Ammar-net.lnk" "$INSTDIR\Ammar-net-tray.exe" "" "$INSTDIR\Ammar-net.ico"
  WriteRegStr HKLM "${ARP}" "DisplayName" "Ammar-net"
  WriteRegStr HKLM "${ARP}" "DisplayVersion" "1.8.1"
  WriteRegStr HKLM "${ARP}" "DisplayIcon" "$INSTDIR\Ammar-net.ico"
  WriteRegStr HKLM "${ARP}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKLM "${ARP}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegDWORD HKLM "${ARP}" "NoModify" 1
  WriteRegDWORD HKLM "${ARP}" "NoRepair" 1
SectionEnd
Section "Start at Sign-In and launch now (password required)"
  ClearErrors
  ExecWait '"$INSTDIR\Ammar-net.exe" autostart on' $0
  IfErrors signInFailed
  StrCmp $0 0 signInReady signInFailed
  signInFailed:
    MessageBox MB_ICONEXCLAMATION "Installed, but sign-in could not be verified. Run Check-Startup.cmd to inspect the task." /SD IDOK
    SetErrorLevel 2
    Goto doneSignIn
  signInReady:
    ClearErrors
    ExecWait '"$SYSDIR\schtasks.exe" /Run /TN "Ammar-net"' $0
    IfErrors launchFallback
    StrCmp $0 0 doneSignIn launchFallback
  launchFallback:
    Exec '"$INSTDIR\Ammar-net-tray.exe"'
    MessageBox MB_ICONEXCLAMATION "Windows could not launch the task now. Opening the tray directly. Run Check-Startup.cmd to inspect the task." /SD IDOK
    SetErrorLevel 3
  doneSignIn:
SectionEnd
Section "Uninstall"
  SetRegView 64
  SetShellVarContext all
  StrCpy $INSTDIR "$PROGRAMFILES64\Ammar-net"
  ExecWait '"$INSTDIR\Ammar-net.exe" quit' $0
  StrCmp $0 0 +3
  MessageBox MB_ICONEXCLAMATION "Close the running tray app first." /SD IDOK
  Abort
  Sleep 1200
  ExecWait '"$SYSDIR\schtasks.exe" /Delete /TN "Ammar-net" /F'
  Delete "$DESKTOP\Ammar-net.lnk"
  Delete "$SMPROGRAMS\Ammar-net.lnk"
  Delete "$INSTDIR\Ammar-net.exe"
  Delete "$INSTDIR\Ammar-net-tray.exe"
  Delete "$INSTDIR\wintun.dll"
  Delete "$INSTDIR\wintun-LICENSE.txt"
  Delete "$INSTDIR\LICENSE"
  Delete "$INSTDIR\THIRD-PARTY-NOTICES.md"
  Delete "$INSTDIR\Ammar-net.ico"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  DeleteRegKey HKLM "${ARP}"
  DeleteRegKey HKLM "SOFTWARE\Ammar-net\Controls"
SectionEnd
