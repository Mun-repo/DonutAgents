# Donut Agents installer for Windows.
#   irm https://raw.githubusercontent.com/Mun-repo/DonutAgents/main/scripts/install.ps1 | iex
# Downloads the latest release, checks its SHA-256, and puts /donut in Claude Code. No admin rights needed.
$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
[Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12

$arch = if ($env:PROCESSOR_ARCHITECTURE -eq 'ARM64') { 'arm64' } else { 'amd64' }
$name = "donut-windows-$arch.exe"
$base = 'https://github.com/Mun-repo/DonutAgents/releases/latest/download'
$tmp = Join-Path ([IO.Path]::GetTempPath()) ("donut-" + [Guid]::NewGuid().ToString('N') + ".exe")

Write-Host ''
Write-Host '  Donut Agents' -ForegroundColor Magenta
Write-Host '  Downloading...'
Invoke-WebRequest "$base/$name" -OutFile $tmp -UseBasicParsing
$sums = (Invoke-WebRequest "$base/checksums.txt" -UseBasicParsing).Content
if ($sums -is [byte[]]) { $sums = [Text.Encoding]::UTF8.GetString($sums) }
$want = ($sums -split "`n" | Where-Object { $_ -match [regex]::Escape($name) } | Select-Object -First 1) -split '\s+' | Select-Object -First 1
$got = (Get-FileHash $tmp -Algorithm SHA256).Hash.ToLower()
if (-not $want -or $want.ToLower() -ne $got) { Remove-Item $tmp -Force; throw 'The download does not match its checksum. Nothing was installed.' }

& $tmp install
$code = $LASTEXITCODE
Remove-Item $tmp -Force -ErrorAction SilentlyContinue
if ($code -ne 0) { throw 'Install failed.' }
Write-Host ''
