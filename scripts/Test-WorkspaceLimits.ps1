#Requires -Version 7.4
[CmdletBinding()]
param([Parameter(Mandatory)][string]$Path)

$ErrorActionPreference = 'Stop'
$report = Get-Content -LiteralPath $Path -Raw | ConvertFrom-Json
if ($report.lines -ne 50000 -or $report.edits -ne 500) {
    throw 'Release measurements require 500 edits on a 50,000-line document.'
}

function Test-MeasurementLimit([string]$Name, $Value, [double]$Limit) {
    if ($Value -isnot [ValueType] -or $Value -is [bool] -or
        ![double]::IsFinite($Value) -or $Value -le 0 -or $Value -gt $Limit) {
        throw "Invalid or excessive $Name. Measured '$Value', limit $Limit."
    }
}

Test-MeasurementLimit 'warm lookup p95 (ms)' $report.warmGet.p95Ms 25
Test-MeasurementLimit 'staged edit p95 (ms)' $report.mcp.p95Ms 500
Test-MeasurementLimit 'peak server memory (bytes)' $report.peakServerBytes 128MB
Test-MeasurementLimit 'largest reply (bytes)' $report.largestReplyBytes 4KB
Write-Output 'Workspace measurements passed all four release limits.'
