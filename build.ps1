$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
$go = Join-Path $PSScriptRoot '.tools\go\bin\go.exe'
if (!(Test-Path -LiteralPath $go)) {$go = 'go.exe'}
if ((& $go version) -notmatch 'go1\.20\.') { throw 'Go 1.20.x gerekli' }
$env:CGO_ENABLED = '0'
$env:GOARCH = '386'
$env:GOOS = 'windows'
& $go test -count=1 ./...
if ($LASTEXITCODE) { throw 'Testler başarısız' }
& $go vet ./...
if ($LASTEXITCODE) { throw 'Go vet başarısız' }
$version = (Get-Content -LiteralPath 'VERSION' -Raw).Trim()
$ld = "-s -w -X main.appVersion=$version"
& $go build -tags admin -trimpath "-ldflags=$ld" -o vaio_agent.exe .
if ($LASTEXITCODE) { throw 'Windows derlenemedi' }
$env:GOOS = 'linux'
& $go build -trimpath "-ldflags=$ld" -o vaio_agent_linux_x86 .
if ($LASTEXITCODE) { throw 'Linux derlenemedi' }
New-Item -ItemType Directory -Path build -Force | Out-Null
$files = @('admin','*.go','go.mod','go.sum','AGENTS.md','VERSION','README.md','config.example.json','Vaio.html','vaio.manifest','vaio.rc','vaio.ico','vaio-icon.png','vaio_hero.png','generate_icon.py','build.ps1','vaio_agent.exe','vaio_agent_linux_x86')
Compress-Archive -Path $files -DestinationPath build\Vaio-Paket.zip -Force
Copy-Item -LiteralPath 'build\Vaio-Paket.zip' -Destination "build\Vaio-Paket-v$version.zip" -Force
"Build OK (v$version)"

