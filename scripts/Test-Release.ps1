#Requires -Version 7.0
# Run against the local build or the exact artifacts downloaded from CI.
[CmdletBinding()]
param(
    [Parameter(Mandatory)][string]$Directory,
    [Parameter(Mandatory)][string]$Version
)
$ErrorActionPreference = 'Stop'
$sums = @(Get-Content -LiteralPath "$Directory/SHA256SUMS")
if ($sums.Count -ne 4) { throw 'Expected four archive hashes.' }
$scratch = New-Item -ItemType Directory -Path "$PSScriptRoot/../.build/smoke-$([guid]::NewGuid())"
$previousCLI = $env:LDL_CLI
try {
    if (!$env:LDL_CLI) {
        $reader = if ($IsWindows) { 'ldl.exe' } else { 'ldl' }
        $env:LDL_CLI = Join-Path $scratch.FullName $reader
        go -C "$PSScriptRoot/.." build -o $env:LDL_CLI .
        if ($LASTEXITCODE -ne 0) { throw 'Failed to build the TON reader.' }
    }
    foreach ($name in 'ldl-helper','ldl-extract','ldl-sales-reviews','ldl-draft') {
        $file = "$name-$Version.zip"
        $archive = Join-Path $Directory $file
        $hash = (Get-FileHash -LiteralPath $archive).Hash.ToLowerInvariant()
        if ("$hash  $file" -cnotin $sums) { throw "Checksum mismatch for $file" }
        [IO.Compression.ZipFile]::ExtractToDirectory($archive, "$scratch/$name")
    }
    $cli = "$scratch/ldl-helper/ldl-helper/ldl.ps1"
    if ((& $cli version) -cne $Version) { throw 'Packaged helper version mismatch.' }
    $plan = & $cli plan | ConvertFrom-Json
    if ($plan.generate.Count -ne 3) { throw 'Unexpected packaged plan.' }
    $null = & $cli translate -OutputDirectory "$scratch/out"
    $null = & $cli check -OutputDirectory "$scratch/out"
    $null = & "$scratch/ldl-sales-reviews/ldl-sales-reviews/bundle/Convert-ReviewLibrary.ps1" -OutputDirectory "$scratch/out" -Check
    foreach ($file in 'ldl-draft/README.md','ldl-draft/docs/design.md',
        'ldl-extract/ldl-extract/SKILL.md','ldl-extract/ldl-extract/references/draft.md',
        'ldl-sales-reviews/ldl-sales-reviews/SKILL.md') {
        if (!(Test-Path -LiteralPath "$scratch/$file" -PathType Leaf)) { throw "Missing packaged file $file" }
    }
    Write-Output "Verified LDL $Version checksums, four archives and offline helper in $Directory"
} finally {
    $env:LDL_CLI = $previousCLI
    $parent = (Resolve-Path "$PSScriptRoot/../.build").Path
    if ($scratch.Parent.FullName -eq $parent -and $scratch.Name -like 'smoke-*') {
        Remove-Item -LiteralPath $scratch.FullName -Recurse -Force
    }
}
