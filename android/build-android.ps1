# Vaio Agent — Official Android SDK (API 29-34 / Android 10+) APK Builder
$ErrorActionPreference = "Stop"

$AndroidDir = $PSScriptRoot
$RootDir = Split-Path -Parent $AndroidDir
$SdkDir = if ($env:ANDROID_HOME) { $env:ANDROID_HOME } else { "C:\Antigravity\android-sdk" }
$JdkDir = if ($env:JAVA_HOME) { $env:JAVA_HOME } else { "C:\Antigravity\jdk-17" }

$BuildToolsDir = Join-Path $SdkDir "build-tools\34.0.0"
$PlatformJar = Join-Path $SdkDir "platforms\android-34\android.jar"

$Aapt2 = Join-Path $BuildToolsDir "aapt2.exe"
$Zipalign = Join-Path $BuildToolsDir "zipalign.exe"
$Apksigner = Join-Path $BuildToolsDir "apksigner.bat"
$D8 = Join-Path $BuildToolsDir "d8.bat"

$Javac = Join-Path $JdkDir "bin\javac.exe"
$Keytool = Join-Path $JdkDir "bin\keytool.exe"

$env:JAVA_HOME = $JdkDir
$env:ANDROID_HOME = $SdkDir

$Version = (Get-Content -LiteralPath (Join-Path $RootDir "VERSION") -Raw).Trim()
$BuildDir = Join-Path $AndroidDir "build"
if (Test-Path $BuildDir) { Remove-Item $BuildDir -Recurse -Force }
New-Item -ItemType Directory -Path "$BuildDir\classes", "$BuildDir\dex", "$BuildDir\gen" -Force | Out-Null

Write-Host "[1/6] Compiling Android resources (aapt2 compile)..." -ForegroundColor Cyan
& $Aapt2 compile --dir (Join-Path $AndroidDir "res") -o "$BuildDir\res.zip"
if ($LASTEXITCODE) { throw "aapt2 compile failed" }

Write-Host "[2/6] Linking manifest & generating R.java (aapt2 link)..." -ForegroundColor Cyan
& $Aapt2 link -I $PlatformJar `
    --manifest (Join-Path $AndroidDir "AndroidManifest.xml") `
    --java "$BuildDir\gen" `
    --min-sdk-version 29 `
    --target-sdk-version 34 `
    -o "$BuildDir\app-base.apk" `
    "$BuildDir\res.zip"
if ($LASTEXITCODE) { throw "aapt2 link failed" }

Write-Host "[3/6] Compiling Java sources (javac)..." -ForegroundColor Cyan
$JavaFiles = Get-ChildItem -Path (Join-Path $AndroidDir "src"), "$BuildDir\gen" -Filter "*.java" -Recurse | Select-Object -ExpandProperty FullName
& $Javac -encoding UTF-8 --release 11 -cp $PlatformJar -d "$BuildDir\classes" $JavaFiles
if ($LASTEXITCODE) { throw "javac failed" }

Write-Host "[4/6] Generating DEX bytecode (d8 --min-api 29)..." -ForegroundColor Cyan
$ClassFiles = Get-ChildItem -Path "$BuildDir\classes" -Filter "*.class" -Recurse | Select-Object -ExpandProperty FullName
& $D8 --lib $PlatformJar --min-api 29 --output "$BuildDir\dex" $ClassFiles
if ($LASTEXITCODE) { throw "d8 failed" }

Write-Host "[5/6] Packaging classes.dex & aligning APK (zipalign)..." -ForegroundColor Cyan
Add-Type -AssemblyName System.IO.Compression
Add-Type -AssemblyName System.IO.Compression.FileSystem
$BaseApk = "$BuildDir\app-base.apk"
$zip = [System.IO.Compression.ZipFile]::Open($BaseApk, [System.IO.Compression.ZipArchiveMode]::Update)
[System.IO.Compression.ZipFileExtensions]::CreateEntryFromFile($zip, "$BuildDir\dex\classes.dex", "classes.dex") | Out-Null
$zip.Dispose()

$AlignedApk = "$BuildDir\app-aligned.apk"
& $Zipalign -f -p 4 $BaseApk $AlignedApk
if ($LASTEXITCODE) { throw "zipalign failed" }
& $Zipalign -c 4 $AlignedApk
if ($LASTEXITCODE) { throw "zipalign verify failed" }

Write-Host "[6/6] Signing & verifying APK (apksigner v2/v3)..." -ForegroundColor Cyan
$KeystorePath = Join-Path $AndroidDir "vaio_agent.keystore"
if (!(Test-Path $KeystorePath)) {
    & $Keytool -genkeypair -v -keystore $KeystorePath -alias vaioagent -keyalg RSA -keysize 2048 -validity 10000 `
        -storepass "VaioAgent2026!" -keypass "VaioAgent2026!" `
        -dname "CN=VaioAgent,OU=TayfunTuna,O=TayfunTuna,L=Istanbul,ST=Istanbul,C=TR"
    if ($LASTEXITCODE) { throw "keytool failed" }
}

$OutApk = Join-Path $AndroidDir "vaio-agent-android-v$Version.apk"
if (Test-Path $OutApk) { Remove-Item $OutApk -Force }

& $Apksigner sign `
    --ks $KeystorePath `
    --ks-pass "pass:VaioAgent2026!" `
    --key-pass "pass:VaioAgent2026!" `
    --ks-key-alias vaioagent `
    --min-sdk-version 29 `
    --v1-signing-enabled true `
    --v2-signing-enabled true `
    --v3-signing-enabled true `
    --out $OutApk `
    $AlignedApk
if ($LASTEXITCODE) { throw "apksigner sign failed" }

& $Apksigner verify --verbose --min-sdk-version 29 $OutApk
if ($LASTEXITCODE) { throw "apksigner verify failed" }

$sz = [math]::Round((Get-Item $OutApk).Length / 1KB, 1)
Write-Host "Android APK build OK (v$Version) -> $OutApk ($sz KB)" -ForegroundColor Green
