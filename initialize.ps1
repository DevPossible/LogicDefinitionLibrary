#Requires -Version 7.0
# Cache the TON module for offline development.
[CmdletBinding()]
param()
$ErrorActionPreference = 'Stop'

if (-not (Get-Command git -ErrorAction SilentlyContinue)) {
    throw 'Install Git 2 or later using the platform command in aa.config.yaml.'
}
if ((git --version) -notmatch '^git version (\d+)' -or [int]$Matches[1] -lt 2) {
    throw 'Git 2 or later is required.'
}
foreach ($folder in 'features', 'src', 'tests/unit', 'tests/integration', 'tests/e2e') {
    New-Item -ItemType Directory -Path (Join-Path $PSScriptRoot $folder) -Force | Out-Null
}
if (!(Get-Command go -ErrorAction SilentlyContinue)) { throw 'Install Go 1.25 or later.' }
go -C $PSScriptRoot mod download
if ($LASTEXITCODE -ne 0) { throw 'Failed to cache Go dependencies.' }
Write-Output 'LDL workspace ready.'
