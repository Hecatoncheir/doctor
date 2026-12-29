Unicode True
Name "Doctor ${VERSION}"
OutFile "../dist/Doctor-${VERSION}-windows-${ARCH}-setup.exe"
RequestExecutionLevel user
InstallDir "$LOCALAPPDATA\Programs\Doctor"
SetCompressor /SOLID lzma
!define UninstallKey "Software\Microsoft\Windows\CurrentVersion\Uninstall\Doctor"

Page instfiles
UninstPage uninstConfirm
UninstPage instfiles
LoadLanguageFile "${NSISDIR}\Contrib\Language files\Russian.nlf"

Section
    SetOutPath "$INSTDIR"
    File /oname=doctor.exe "../dist/doctor-windows-${ARCH}.exe"
    WriteUninstaller "$INSTDIR\uninstall.exe"
    CreateShortcut "$SMPROGRAMS\Doctor.lnk" "$INSTDIR\doctor.exe"
    WriteRegStr HKCU "${UninstallKey}" "DisplayName" "Doctor"
    WriteRegStr HKCU "${UninstallKey}" "DisplayVersion" "${VERSION}"
    WriteRegStr HKCU "${UninstallKey}" "DisplayIcon" "$INSTDIR\doctor.exe"
    WriteRegStr HKCU "${UninstallKey}" "UninstallString" '"$INSTDIR\uninstall.exe"'
SectionEnd

Section "Uninstall"
    Delete "$SMPROGRAMS\Doctor.lnk"
    Delete "$INSTDIR\doctor.exe"
    Delete "$INSTDIR\uninstall.exe"
    RMDir "$INSTDIR"
    DeleteRegKey HKCU "${UninstallKey}"
SectionEnd
