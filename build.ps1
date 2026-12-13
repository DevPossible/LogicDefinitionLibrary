#Requires -Version 7.0
# Validate documents and the TON profiles used by the PowerShell pilot.
[CmdletBinding()]
param([switch]$Lint)
$ErrorActionPreference = 'Stop'

$documents = @(Get-Item "$PSScriptRoot/README.md") + @(Get-ChildItem "$PSScriptRoot/docs" -Recurse -Filter *.md)
foreach ($file in $documents) {
    $body = Get-Content -Raw -LiteralPath $file.FullName
    if ($body -notmatch '^# ') { throw "Missing title in $file" }
    foreach ($link in [regex]::Matches($body, '\]\((?!https?://|#)([^)#]+)')) {
        $target = Join-Path $file.DirectoryName $link.Groups[1].Value
        if (-not (Test-Path -LiteralPath $target)) { throw "Broken link in $file to $target" }
    }
    if ($Lint -and $body -match '(?m)[ \t]+\r?$|\t') { throw "Check whitespace in $file" }
}
if ($Lint) {
    $issues = & "$PSScriptRoot/scripts/aa-sdlc/Test-FeatureProvenance.ps1" -FeaturesRoot "$PSScriptRoot/features"
    if ($issues) { throw ($issues -join [Environment]::NewLine) }
}
Write-Output "Checked $($documents.Count) Markdown files (lint=$Lint)."
foreach ($inputFile in Get-ChildItem "$PSScriptRoot/docs/examples" -File -Filter *.ton) {
    $null = & "$PSScriptRoot/docs/examples/Read-Ldl.ps1" $inputFile.FullName
}
& "$PSScriptRoot/docs/examples/Convert-ReviewLibrary.ps1" -OutputDirectory "$PSScriptRoot/docs/examples/generated" -Check
& "$PSScriptRoot/scripts/Export-ReviewSkill.ps1"
