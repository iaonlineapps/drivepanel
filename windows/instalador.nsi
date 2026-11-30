; Instalador de «DrivePanel para Windows» (NSIS). Lo compila build.sh.
; Se instala solo para el usuario (sin permisos de administrador) en %LOCALAPPDATA%\Programs\DrivePanel.
Unicode true
!include "MUI2.nsh"
!ifndef VERSION
  !define VERSION "1.0.0"
!endif

Name "DrivePanel para Windows"
OutFile "build\DrivePanel-Windows-Instalador.exe"
InstallDir "$LOCALAPPDATA\Programs\DrivePanel"
RequestExecutionLevel user
SetCompressor /SOLID lzma
BrandingText "DrivePanel ${VERSION} · IA Online Apps"

VIProductVersion "${VERSION}.0"
VIAddVersionKey /LANG=1034 "ProductName" "DrivePanel para Windows"
VIAddVersionKey /LANG=1034 "FileDescription" "Instalador de DrivePanel para Windows"
VIAddVersionKey /LANG=1034 "CompanyName" "IA Online Apps"
VIAddVersionKey /LANG=1034 "LegalCopyright" "© 2026 IA Online Apps"
VIAddVersionKey /LANG=1034 "FileVersion" "${VERSION}"
VIAddVersionKey /LANG=1034 "ProductVersion" "${VERSION}"

!define MUI_ICON "icon.ico"
!define MUI_UNICON "icon.ico"
!define MUI_FINISHPAGE_RUN "$INSTDIR\DrivePanelWindows.exe"
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "Spanish"
!insertmacro MUI_LANGUAGE "English"

LangString AskData ${LANG_SPANISH} "¿Borrar también los ajustes (cuenta y carpetas elegidas)? Tus archivos no se tocan."
LangString AskData ${LANG_ENGLISH} "Also delete the settings (account and chosen folders)? Your files are not touched."

!define UNKEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\DrivePanelWindows"
!define RUNKEY "Software\Microsoft\Windows\CurrentVersion\Run"

;  Cierra la versión que esté abierta para poder sustituirla. Primero se lo pide con
; amabilidad (--quit); si sigue abierta, la cierra a la fuerza; y si aun así Windows
; no deja tocar el archivo, lo aparta con otro nombre (un programa abierto se puede
; renombrar aunque no se pueda sobrescribir).
Function CloseOld
  Delete "$INSTDIR\DrivePanelWindows.old"
  IfFileExists "$INSTDIR\DrivePanelWindows.exe" 0 closed
  ExecWait '"$INSTDIR\DrivePanelWindows.exe" --quit'
  StrCpy $0 0
  wait:
    ClearErrors
    Delete "$INSTDIR\DrivePanelWindows.exe"
    IfErrors 0 closed
    IntOp $0 $0 + 1
    IntCmp $0 5 force
    IntCmp $0 10 rename
    Sleep 1000
    Goto wait
  force:
    nsExec::Exec 'taskkill /F /IM DrivePanelWindows.exe'
    Pop $1
    Sleep 1000
    Goto wait
  rename:
    ClearErrors
    Rename "$INSTDIR\DrivePanelWindows.exe" "$INSTDIR\DrivePanelWindows.old"
  closed:
FunctionEnd

Section "DrivePanel"
  SetOutPath "$INSTDIR"
  Call CloseOld
  File "build\DrivePanelWindows.exe"
  File "/oname=DrivePanel.ico" "icon.ico"
  WriteUninstaller "$INSTDIR\Desinstalar.exe"
  CreateShortCut "$SMPROGRAMS\DrivePanel.lnk" "$INSTDIR\DrivePanelWindows.exe" "" "$INSTDIR\DrivePanel.ico"
  CreateShortCut "$DESKTOP\DrivePanel.lnk" "$INSTDIR\DrivePanelWindows.exe" "" "$INSTDIR\DrivePanel.ico"
  WriteRegStr HKCU "${RUNKEY}" "DrivePanelWindows" '"$INSTDIR\DrivePanelWindows.exe" --background'
  WriteRegStr HKCU "${UNKEY}" "DisplayName" "DrivePanel para Windows"
  WriteRegStr HKCU "${UNKEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${UNKEY}" "Publisher" "IA Online Apps"
  WriteRegStr HKCU "${UNKEY}" "DisplayIcon" "$INSTDIR\DrivePanel.ico"
  WriteRegStr HKCU "${UNKEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${UNKEY}" "UninstallString" '"$INSTDIR\Desinstalar.exe"'
  WriteRegDWORD HKCU "${UNKEY}" "NoModify" 1
  WriteRegDWORD HKCU "${UNKEY}" "NoRepair" 1
SectionEnd

Section "Uninstall"
  ExecWait '"$INSTDIR\DrivePanelWindows.exe" --quit'
  Sleep 1500
  Delete "$INSTDIR\DrivePanelWindows.exe"
  Delete "$INSTDIR\DrivePanel.ico"
  Delete "$INSTDIR\Desinstalar.exe"
  RMDir "$INSTDIR"
  Delete "$SMPROGRAMS\DrivePanel.lnk"
  Delete "$DESKTOP\DrivePanel.lnk"
  DeleteRegValue HKCU "${RUNKEY}" "DrivePanelWindows"
  DeleteRegKey HKCU "${UNKEY}"
  IfFileExists "$APPDATA\DrivePanelSync\config.json" 0 done
    MessageBox MB_YESNO|MB_ICONQUESTION "$(AskData)" IDNO done
    RMDir /r "$APPDATA\DrivePanelSync"
  done:
SectionEnd
