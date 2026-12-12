#Requires -Version 7.0
# Package the committed draft for review. This is not an LDL release.
[CmdletBinding()]
param()
$ErrorActionPreference = 'Stop'

$changes = git -C $PSScriptRoot status --porcelain
if ($LASTEXITCODE -ne 0 -or $changes) { throw 'Commit the draft before packaging it.' }
& "$PSScriptRoot/build.ps1" -Lint
& "$PSScriptRoot/test.ps1"
$commit = git -C $PSScriptRoot rev-parse --verify HEAD
if ($LASTEXITCODE -ne 0) { throw 'No committed draft found.' }
$dist = New-Item -ItemType Directory -Force -Path "$PSScriptRoot/.dist"
$path = Join-Path $dist.FullName "LDL-draft-$commit.zip"
if (-not (Test-Path $path)) {
    git -C $PSScriptRoot archive --format=zip --output=$path $commit README.md docs skills
    if ($LASTEXITCODE -ne 0) { throw 'Failed to archive the draft.' }
}
Get-FileHash -LiteralPath $path
$extract = Join-Path $dist.FullName "ldl-extract-$commit.zip"
if (-not (Test-Path $extract)) {
    git -C $PSScriptRoot archive --format=zip --output=$extract "${commit}:skills" ldl-extract
    if ($LASTEXITCODE -ne 0) { throw 'Failed to archive the extraction skill.' }
}
Get-FileHash -LiteralPath $extract
$skill = Join-Path $dist.FullName "ldl-sales-reviews-$commit.zip"
if (-not (Test-Path $skill)) {
    $folder = Join-Path $PSScriptRoot '.build/skills/ldl-sales-reviews'
    $expected = 'SKILL.md', 'bundle/reviews.ldl.json', 'bundle/checkout.ldl.json', 'bundle/consumer.json',
        'bundle/Convert-ReviewLibrary.ps1', 'bundle/Get-ReviewPlan.ps1'
    $actual = Get-ChildItem $folder -Recurse -File -Force | ForEach-Object {
        [IO.Path]::GetRelativePath($folder, $_.FullName).Replace('\', '/')
    }
    if (Compare-Object $expected $actual -CaseSensitive) { throw 'Unexpected review skill contents.' }
    Compress-Archive -LiteralPath $folder -DestinationPath $skill
}
Get-FileHash -LiteralPath $skill
