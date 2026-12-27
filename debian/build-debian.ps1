$ErrorActionPreference = 'Stop'
$debianDir = $PSScriptRoot
$rootDir = Split-Path -Parent $debianDir
Set-Location $rootDir

$go = Join-Path $rootDir '.tools\go\bin\go.exe'
if (!(Test-Path -LiteralPath $go)) { $go = 'go.exe' }
if ((& $go version) -notmatch 'go1\.20\.') { throw 'Go 1.20.x gerekli' }

$version = (Get-Content -LiteralPath (Join-Path $rootDir 'VERSION') -Raw).Trim()
$ld = "-s -w -X main.appVersion=$version"

$env:CGO_ENABLED = '0'
$env:GOOS = 'linux'
$env:GOARCH = '386'
$env:GO386 = 'sse2'

& $go vet ./...
if ($LASTEXITCODE) { throw 'Go vet (linux/386) basarisiz' }

# Normalize line endings to LF for Linux shell scripts / desktop file
foreach ($f in @('install.sh', 'uninstall.sh', 'update.sh', 'vaio-agent.desktop')) {
    $p = Join-Path $debianDir $f
    if (Test-Path -LiteralPath $p) {
        $text = [System.IO.File]::ReadAllText($p) -replace "`r`n", "`n"
        [System.IO.File]::WriteAllText($p, $text, (New-Object System.Text.UTF8Encoding($false)))
    }
}

$outBin = Join-Path $debianDir 'vaio_agent'
& $go build -trimpath "-ldflags=$ld" -o $outBin .
if ($LASTEXITCODE) { throw 'Linux i386 (antiX/Debian) derlenemedi' }

Copy-Item -LiteralPath (Join-Path $rootDir 'config.example.json') -Destination (Join-Path $debianDir 'config.example.json') -Force
Copy-Item -LiteralPath (Join-Path $rootDir 'vaio-icon.png') -Destination (Join-Path $debianDir 'vaio-icon.png') -Force

# Package archive preserving structure (tar.gz preferred for Linux)
$archive = Join-Path $debianDir "vaio-agent-debian-i386-v$version.tar.gz"
if (Test-Path -LiteralPath $archive) { Remove-Item -LiteralPath $archive -Force }
tar -czf $archive -C $debianDir vaio_agent install.sh uninstall.sh update.sh vaio-agent.desktop vaio-icon.png config.example.json README-debian.md
if ($LASTEXITCODE) { throw 'tar.gz arsivi olusturulamadi' }

Write-Host "Debian/antiX build OK (v$version) -> $outBin"
Write-Host "Paket -> $archive"
