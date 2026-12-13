#Requires -Version 7.0
# Return validated JSON for PowerShell. Never reserialize the authored TON file.
param([Parameter(Mandatory)][string]$Path)
$ErrorActionPreference = 'Stop'
$file = (Resolve-Path -LiteralPath $Path).Path
if ($env:LDL_CLI) {
    $result = & $env:LDL_CLI read $file
} elseif (Test-Path "$PSScriptRoot/../../src/cli/ton.go") {
    $result = & go -C "$PSScriptRoot/../.." run . read $file
} else {
    $result = & ldl read $file
}
if ($LASTEXITCODE -ne 0) { throw "LDL validation failed for $file" }
$result
