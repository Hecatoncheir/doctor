$ErrorActionPreference = 'Stop'
$nsis = "${env:ProgramFiles(x86)}\NSIS\makensis.exe"
if (!(Test-Path $nsis)) {
    choco install nsis -y --no-progress
    if ($LASTEXITCODE) { throw "Не удалось установить NSIS" }
}
$vs = & "${env:ProgramFiles(x86)}\Microsoft Visual Studio\Installer\vswhere.exe" -latest -products '*' -property installationPath
$crt = Get-Item "$vs\VC\Redist\MSVC\*\x64\Microsoft.VC*.CRT" | Sort-Object FullName -Descending | Select-Object -First 1
$bundle = 'desktop\build\windows\x64\runner\Release'
foreach ($dll in 'msvcp140.dll', 'vcruntime140.dll', 'vcruntime140_1.dll') {
    Copy-Item (Join-Path $crt.FullName $dll) $bundle
}
Copy-Item dist\doctor-windows-amd64.exe "$bundle\doctor.exe"
& $nsis /V2 "/DVERSION=$env:VERSION" packaging\desktop-windows.nsi
if ($LASTEXITCODE) { throw "Ошибка сборки NSIS" }
$setup = ".\dist\Doctor-Desktop-$env:VERSION-windows-amd64-setup.exe"
$result = Start-Process $setup -ArgumentList '/S' -Wait -PassThru
if ($result.ExitCode -ne 0) { throw "Ошибка установки" }
$app = "$env:LOCALAPPDATA\Programs\Doctor Desktop"
foreach ($path in 'doctor.exe', 'doctor_desktop.exe', 'data\app.so', 'flutter_windows.dll') {
    if ((Get-FileHash "$app\$path").Hash -ne (Get-FileHash "$bundle\$path").Hash) {
        throw "Ошибка проверки $path"
    }
}
if ((& "$app\doctor.exe" version) -ne "doctor $env:VERSION") { throw "Неверная версия ядра" }
$gui = Start-Process "$app\doctor_desktop.exe" -PassThru
try {
    Start-Sleep 8
    if ($gui.HasExited -or !(Get-CimInstance Win32_Process -Filter "ParentProcessId=$($gui.Id) AND Name='doctor.exe'")) {
        throw "Окно или ядро не запустилось"
    }
} finally {
    if (!$gui.HasExited) { $gui.Kill($true) }
}
