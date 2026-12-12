#Requires -Version 7.0
# Git and PowerShell are the only prerequisites for this documentation project.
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
Write-Output 'Documentation workspace ready.'
