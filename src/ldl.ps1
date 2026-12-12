#Requires -Version 7.0
# Offline command line for the review pilot.
[CmdletBinding()]
param(
    [Parameter(Position=0)]
    [ValidateSet('help','version','plan','translate','check')]
    [string]$Command = 'help',
    [string]$Manifest,
    [string]$OutputDirectory
)
$ErrorActionPreference = 'Stop'
$bundle = Join-Path $PSScriptRoot 'bundle'
$installed = Test-Path -LiteralPath "$PSScriptRoot/VERSION"
if (!$installed) { $bundle = Join-Path $PSScriptRoot '../docs/examples' }
if (!$Manifest) { $Manifest = Join-Path $bundle 'consumer.json' }
switch ($Command) {
    'help' {
        'LDL sales review pilot (PowerShell 7)'
        '  ./ldl.ps1 version'
        '  ./ldl.ps1 plan [-Manifest consumer.json]'
        '  ./ldl.ps1 translate -OutputDirectory <new folder> [-Manifest consumer.json]'
        '  ./ldl.ps1 check -OutputDirectory <generated folder> [-Manifest consumer.json]'
    }
    'version' {
        if ($installed) { (Get-Content "$PSScriptRoot/VERSION" -Raw).Trim() }
        else { & "$PSScriptRoot/../scripts/get-version.ps1" }
    }
    'plan' {
        $consumer = Get-Content -LiteralPath $Manifest -Raw | ConvertFrom-Json
        & "$bundle/Get-ReviewPlan.ps1" -Consumer $consumer | ConvertTo-Json -Depth 16
    }
    default {
        if (!$OutputDirectory) { throw 'Specify -OutputDirectory for translate or check.' }
        $check = $Command -eq 'check'
        if (!$check -and (Test-Path -LiteralPath $OutputDirectory)) {
            throw 'Translate into a new directory to preserve existing files.'
        }
        & "$bundle/Convert-ReviewLibrary.ps1" -Manifest $Manifest -OutputDirectory $OutputDirectory -Check:$check
    }
}
