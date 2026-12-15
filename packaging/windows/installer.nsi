; CmdTab's Windows installer: installs for every user in Program Files,
; with a Start menu shortcut and an uninstaller that Settings > Apps lists.
; Windows 10 and 11, x64 and Arm64. Built by the release workflow:
;
;   makensis -DVERSION=0.2.0 -DARCH=amd64 -DSRCDIR=build/windows-amd64 \
;     -DICON=build/cmdtab.ico -DOUTFILE=build/CmdTab-0.2.0-windows-amd64-setup.exe \
;     packaging/windows/installer.nsi

Unicode true
ManifestDPIAware true
SetCompressor /SOLID lzma

!define APP "CmdTab"
!define EXE "CmdTab.exe"
!define UNINSTALL_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\dev.cmdtab.app"

Name "${APP}"
OutFile "${OUTFILE}"
InstallDir "$PROGRAMFILES64\${APP}"
InstallDirRegKey HKLM "${UNINSTALL_KEY}" "InstallLocation"
RequestExecutionLevel admin
BrandingText " "

!define MUI_ICON "${ICON}"
!define MUI_UNICON "${ICON}"
!define MUI_FINISHPAGE_RUN
!define MUI_FINISHPAGE_RUN_TEXT "启动 CmdTab"
!define MUI_FINISHPAGE_RUN_FUNCTION RunApp

!include "MUI2.nsh"
!include "x64.nsh"

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "SimpChinese"
!insertmacro MUI_LANGUAGE "English"

VIProductVersion "${VERSION}.0"
VIAddVersionKey /LANG=${LANG_ENGLISH} "ProductName" "${APP}"
VIAddVersionKey /LANG=${LANG_ENGLISH} "FileDescription" "${APP} Setup"
VIAddVersionKey /LANG=${LANG_ENGLISH} "FileVersion" "${VERSION}"
VIAddVersionKey /LANG=${LANG_ENGLISH} "ProductVersion" "${VERSION}"
VIAddVersionKey /LANG=${LANG_ENGLISH} "LegalCopyright" "CmdTab"

Function .onInit
  ; 64-bit Program Files and registry, also for the Arm64 build.
  ${If} ${RunningX64}
  ${OrIf} ${IsNativeARM64}
    SetRegView 64
  ${Else}
    MessageBox MB_ICONSTOP "CmdTab 需要 64 位的 Windows 10 或 11。"
    Abort
  ${EndIf}
  !insertmacro MUI_LANGDLL_DISPLAY
FunctionEnd

Function un.onInit
  SetRegView 64
FunctionEnd

; Runs the app as the user, not as the elevated installer: a hook in an
; elevated app would follow it, and settings would go to the wrong place.
Function RunApp
  Exec '"$WINDIR\explorer.exe" "$INSTDIR\${EXE}"'
FunctionEnd

Section
  SetShellVarContext all
  ; Quit the running CmdTab so its files can be replaced.
  nsExec::Exec 'taskkill /F /IM ${EXE}'
  Sleep 300
  SetOutPath "$INSTDIR"
  File /r /x .mygo-files "${SRCDIR}/*"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  CreateShortCut "$SMPROGRAMS\${APP}.lnk" "$INSTDIR\${EXE}"

  WriteRegStr HKLM "${UNINSTALL_KEY}" "DisplayName" "${APP}"
  WriteRegStr HKLM "${UNINSTALL_KEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKLM "${UNINSTALL_KEY}" "Publisher" "${APP}"
  WriteRegStr HKLM "${UNINSTALL_KEY}" "DisplayIcon" "$INSTDIR\${EXE}"
  WriteRegStr HKLM "${UNINSTALL_KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKLM "${UNINSTALL_KEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegStr HKLM "${UNINSTALL_KEY}" "QuietUninstallString" '"$INSTDIR\Uninstall.exe" /S'
  WriteRegStr HKLM "${UNINSTALL_KEY}" "URLInfoAbout" "https://github.com/pingtouge2008/CmdTab"
  WriteRegDWORD HKLM "${UNINSTALL_KEY}" "NoModify" 1
  WriteRegDWORD HKLM "${UNINSTALL_KEY}" "NoRepair" 1
SectionEnd

Section "Uninstall"
  SetShellVarContext all
  nsExec::Exec 'taskkill /F /IM ${EXE}'
  Sleep 300
  Delete "$SMPROGRAMS\${APP}.lnk"
  ; The login item CmdTab's settings may have added, for this user.
  DeleteRegValue HKCU "Software\Microsoft\Windows\CurrentVersion\Run" "dev.cmdtab.app"
  DeleteRegValue HKCU "Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run" "dev.cmdtab.app"
  DeleteRegKey HKLM "${UNINSTALL_KEY}"
  RMDir /r "$INSTDIR"
SectionEnd
