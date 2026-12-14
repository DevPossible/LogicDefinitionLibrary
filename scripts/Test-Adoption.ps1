#Requires -Version 7.4
[CmdletBinding()]
param([Parameter(Mandatory)][string]$Cli)

$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
$Cli = (Resolve-Path -LiteralPath $Cli).Path
$repo = Split-Path $PSScriptRoot
$env:LDL_CLI = $Cli
$base = (New-Item -ItemType Directory -Force "$repo/.build").FullName
$work = (New-Item -ItemType Directory -Path "$base/adoption-$([guid]::NewGuid())").FullName
$runner = "$PSScriptRoot/observe-reviews.mjs"

function Assert-AdoptionFailure([string]$Pattern, [string[]]$Arguments) {
    $PSNativeCommandUseErrorActionPreference = $false
    $message = & $Cli @Arguments 2>&1 | Out-String
    if ($LASTEXITCODE -eq 0 -or $message -notmatch $Pattern) {
        throw "Expected '$Pattern' from LDL. Received $message"
    }
}

function Get-AdoptionDigest([string]$Path) {
    (Get-FileHash -LiteralPath $Path).Hash.ToLowerInvariant()
}

function Test-SelectedReview([string]$Folder, [string]$Name) {
    $argsForVerify = @('verify', '--adoption', "$Folder/$Name.ton", '--out', "$Folder/$Name",
        '--observations', "$Folder/$Name.json", '--locked', '--offline')
    & $Cli @argsForVerify
}

function New-ReviewTranslation([string]$Folder, [string]$Name) {
    & $Cli translate --adoption "$Folder/$Name.ton" --out "$Folder/$Name"
    node $runner "$Folder/$Name/resolved.json" "$Folder/$Name.json"
    Test-SelectedReview $Folder $Name
}

try {
    $original = "$work/v1"
    $upgrade = "$work/v2"
    foreach ($folder in @($original, $upgrade)) {
        $null = New-Item -ItemType Directory -Path $folder
        foreach ($inputFile in Get-ChildItem "$repo/docs/examples/adoption" -Filter '*.ton' -File) {
            Copy-Item -LiteralPath $inputFile.FullName -Destination $folder
        }
    }
    New-ReviewTranslation $original 'edit'
    New-ReviewTranslation $original 'summary'
    $pilot = & "$repo/docs/examples/Get-ReviewPlan.ps1"
    $summary = Get-Content "$original/summary/resolved.json" -Raw | ConvertFrom-Json
    $operations = $summary.selection.operations.PSObject.Properties.Name
    $bindings = $summary.selection.bindingRevisions.PSObject.Properties.Name
    if ((Compare-Object $pilot.generate $operations -CaseSensitive) -or
        (Compare-Object $pilot.bindings @($bindings) -CaseSensitive)) { throw 'Selection differs from the PowerShell pilot' }
    $verify = @('verify', '--adoption', "$original/edit.ton", '--out', "$original/edit", '--locked', '--offline')
    Assert-AdoptionFailure 'missing independent observations' $verify
    node $runner "$original/edit/resolved.json" "$work/fault.json" --omit-audit
    Assert-AdoptionFailure 'observation failed' ($verify + @('--observations', "$work/fault.json"))
    if ((Get-Content "$original/edit.json" -Raw).Contains('private note')) { throw 'Confidential value appeared in observations' }

    # Only the editor opts into the upgraded audit set. Switch a whole release
    # directory so rollback restores exact sources, pins, lock and observations.
    $lib = "$upgrade/audit.ldl.ton"
    $consumer = "$upgrade/edit.governance.ton"
    $manifest = "$upgrade/edit.ton"
    $priorLibrary = Get-AdoptionDigest $lib
    $priorConsumer = Get-AdoptionDigest $consumer
    $content = [IO.File]::ReadAllText($lib).Replace('1.0.0', '1.0.1').Replace('Omit note contents.', 'Omit note contents and credential values.')
    [IO.File]::WriteAllText($lib, $content)
    Assert-AdoptionFailure 'SHA-256 mismatch' @('plan', '--adoption', $manifest)
    $content = [IO.File]::ReadAllText($consumer).Replace($priorLibrary, (Get-AdoptionDigest $lib)).
        Replace('example/audit@1.0.0', 'example/audit@1.0.1').
        Replace('id = "example/audit", version = "1.0.0"', 'id = "example/audit", version = "1.0.1"')
    [IO.File]::WriteAllText($consumer, $content)
    [IO.File]::WriteAllText($manifest, [IO.File]::ReadAllText($manifest).Replace($priorConsumer, (Get-AdoptionDigest $consumer)))
    New-ReviewTranslation $upgrade 'edit'
    New-ReviewTranslation $upgrade 'summary'
    $brief = & $Cli explain sales.reviews.editNote --adoption $manifest | Out-String
    if (!$brief.Contains('example/audit@1.0.1#P3') -or !$brief.Contains('credential values')) { throw 'Upgrade missing from explanation' }
    foreach ($file in 'ldl.lock.json','resolved.json','cases.feature','implementation.md') {
        if ((Get-AdoptionDigest "$original/summary/$file") -ne (Get-AdoptionDigest "$upgrade/summary/$file")) { throw "Unrelated target changed in $file" }
    }
    Assert-AdoptionFailure 'fingerprint mismatch' @('verify', '--adoption', $manifest, '--out', "$upgrade/edit", '--observations', "$original/edit.json")
    [IO.File]::AppendAllText($lib, ' ')
    Assert-AdoptionFailure 'SHA-256 mismatch' @('verify', '--adoption', $manifest, '--out', "$upgrade/edit", '--observations', "$upgrade/edit.json")
    Test-SelectedReview $original 'edit'
    Test-SelectedReview $original 'summary'
    Write-Output 'Verified audit delivery, retry, stale and unavailable behavior, read-only selection, policy upgrade, tamper detection and offline rollback.'
} finally {
    $actual = (Resolve-Path -LiteralPath $work).Path
    if ((Split-Path $actual) -ne $base -or (Split-Path $actual -Leaf) -notmatch '^adoption-[0-9a-f-]{36}$') {
        throw 'Unexpected adoption test directory'
    }
    Remove-Item -LiteralPath $actual -Recurse -Force
}
