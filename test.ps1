#Requires -Version 7.0
# Run standalone specification checks. Each script throws on failure.
[CmdletBinding()]
param(
    [ValidateSet('all', 'unit', 'integration', 'e2e')][string]$Tier = 'all',
    [string]$Filter = '*'
)
$ErrorActionPreference = 'Stop'

$tiers = if ($Tier -eq 'all') { 'unit', 'integration', 'e2e' } else { $Tier }
$total = 0
foreach ($name in $tiers) {
    $folder = Join-Path $PSScriptRoot "tests/$name"
    $checks = @(if (Test-Path $folder) {
        Get-ChildItem $folder -File -Filter '*.Tests.ps1' | Where-Object BaseName -Like $Filter
    })
    foreach ($check in $checks) { & $check.FullName }
    Write-Output "$name checks passed: $($checks.Count)"
    $total += $checks.Count
}
if ($total -eq 0 -and $Filter -ne '*') { throw "No checks matched $Filter in $Tier." }
