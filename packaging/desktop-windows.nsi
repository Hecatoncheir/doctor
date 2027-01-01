Unicode True
Name "Doctor Desktop ${VERSION}"
OutFile "../dist/Doctor-Desktop-${VERSION}-windows-amd64-setup.exe"
RequestExecutionLevel user
InstallDir "$LOCALAPPDATA\Programs\Doctor Desktop"
SetCompressor /SOLID lzma
Icon "../desktop/windows/runner/resources/app_icon.ico"
!define Key "Software\Microsoft\Windows\CurrentVersion\Uninstall\DoctorDesktop"

Page instfiles
UninstPage uninstConfirm
UninstPage instfiles
LoadLanguageFile "${NSISDIR}\Contrib\Language files\Russian.nlf"

Section
    SetOutPath "$INSTDIR"
    File /r "..\desktop\build\windows\x64\runner\Release\*.*"
    WriteUninstaller "$INSTDIR\uninstall.exe"
    CreateShortcut "$SMPROGRAMS\Doctor Desktop.lnk" "$INSTDIR\doctor_desktop.exe"
    WriteRegStr HKCU "${Key}" "DisplayName" "Doctor Desktop"
    WriteRegStr HKCU "${Key}" "DisplayVersion" "${VERSION}"
    WriteRegStr HKCU "${Key}" "DisplayIcon" "$INSTDIR\doctor_desktop.exe"
    WriteRegStr HKCU "${Key}" "UninstallString" '"$INSTDIR\uninstall.exe"'
SectionEnd

Section "Uninstall"
    Delete "$SMPROGRAMS\Doctor Desktop.lnk"
    Delete "$INSTDIR\doctor_desktop.exe"
    Delete "$INSTDIR\doctor.exe"
    Delete "$INSTDIR\flutter_windows.dll"
    Delete "$INSTDIR\msvcp140.dll"
    Delete "$INSTDIR\vcruntime140.dll"
    Delete "$INSTDIR\vcruntime140_1.dll"
    RMDir /r "$INSTDIR\data"
    Delete "$INSTDIR\uninstall.exe"
    RMDir "$INSTDIR"
    DeleteRegKey HKCU "${Key}"
SectionEnd
