#Requires -Version 7.0
# Build a versioned repository release from a clean commit.
[CmdletBinding()]
param()
$ErrorActionPreference = 'Stop'

$changes = git -C $PSScriptRoot status --porcelain
if ($LASTEXITCODE -ne 0 -or $changes) { throw 'Commit the draft before packaging it.' }
& "$PSScriptRoot/build.ps1" -Lint
& "$PSScriptRoot/test.ps1"
$commit = git -C $PSScriptRoot rev-parse --verify HEAD
if ($LASTEXITCODE -ne 0) { throw 'No committed draft found.' }
$version = & "$PSScriptRoot/scripts/get-version.ps1"
if ($env:CI_COMMIT_TAG -and $env:CI_COMMIT_TAG -cne "v$version") { throw 'Release tag and version differ.' }
$dist = New-Item -ItemType Directory -Force -Path "$PSScriptRoot/.dist/$commit"
$path = Join-Path $dist.FullName "ldl-draft-$version.zip"
if (-not (Test-Path $path)) {
    git -C $PSScriptRoot archive --format=zip --output=$path $commit README.md docs skills
    if ($LASTEXITCODE -ne 0) { throw 'Failed to archive the draft.' }
}
$extract = Join-Path $dist.FullName "ldl-extract-$version.zip"
if (-not (Test-Path $extract)) {
    git -C $PSScriptRoot archive --format=zip --output=$extract "${commit}:skills" ldl-extract
    if ($LASTEXITCODE -ne 0) { throw 'Failed to archive the extraction skill.' }
}
$skill = Join-Path $dist.FullName "ldl-sales-reviews-$version.zip"
$folder = Join-Path $PSScriptRoot '.build/ton-skills/ldl-sales-reviews'
if (-not (Test-Path $skill)) {
    $expected = 'SKILL.md', 'bundle/reviews.ldl.ton', 'bundle/checkout.ldl.ton', 'bundle/consumer.ton',
        'bundle/Read-Ldl.ps1', 'bundle/Convert-ReviewLibrary.ps1', 'bundle/Get-ReviewPlan.ps1'
    $actual = Get-ChildItem $folder -Recurse -File -Force | ForEach-Object {
        [IO.Path]::GetRelativePath($folder, $_.FullName).Replace('\', '/')
    }
    if (Compare-Object $expected $actual -CaseSensitive) { throw 'Unexpected review skill contents.' }
    [IO.Compression.ZipFile]::CreateFromDirectory($folder, $skill, 'Optimal', $true)
}
$helper = Join-Path $dist.FullName "ldl-helper-$version.zip"
if (!(Test-Path -LiteralPath $helper)) {
    $stage = New-Item -ItemType Directory -Force -Path "$PSScriptRoot/.build/helper-$([guid]::NewGuid())/ldl-helper"
    Copy-Item -LiteralPath "$PSScriptRoot/src/ldl.ps1" -Destination $stage.FullName
    Copy-Item -LiteralPath "$folder/bundle" -Destination $stage.FullName -Recurse
    Set-Content -LiteralPath "$stage/VERSION" -Value $version -NoNewline
    [IO.Compression.ZipFile]::CreateFromDirectory($stage.FullName, $helper, 'Optimal', $true)
}
$sums = foreach ($file in $path, $extract, $skill, $helper) {
    "$((Get-FileHash -LiteralPath $file).Hash.ToLowerInvariant())  $([IO.Path]::GetFileName($file))"
}
$checksum = Join-Path $dist.FullName 'SHA256SUMS'
if (!(Test-Path -LiteralPath $checksum)) {
    Set-Content -LiteralPath $checksum -Value (($sums -join "`n") + "`n") -NoNewline -Encoding utf8NoBOM
}
& "$PSScriptRoot/scripts/Test-Release.ps1" -Directory $dist.FullName -Version $version
