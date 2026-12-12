# Verify release selection in disposable repositories, independent of the developer's tags.
$ErrorActionPreference = 'Stop'
$root = Join-Path $PSScriptRoot "../.."
$versionScript = Join-Path $root 'scripts/get-version.ps1'
$folder = New-Item -ItemType Directory -Path "$root/.build/version-$([guid]::NewGuid())"
$repo = Join-Path $folder.FullName repo

function Invoke-FixtureGit {
    git -C $repo -c user.name=Fixture -c user.email=test@example.invalid -c commit.gpgSign=false -c tag.gpgSign=false -c core.hooksPath=disabled @args | Out-Null
    if ($LASTEXITCODE -ne 0) { throw "Git fixture failed: $args" }
}
function Assert-ReleaseVersion([string]$Expected) {
    $actual = & $versionScript -Repository $repo
    if ($actual -cne $Expected) { throw "Expected $Expected, got $actual" }
}

try {
    $null = New-Item -ItemType Directory -Path $repo
    Invoke-FixtureGit init -q
    Invoke-FixtureGit commit --allow-empty -m 'feat: initial pilot'
    Invoke-FixtureGit tag v0.9.0-preview
    Invoke-FixtureGit tag unrelated
    Assert-ReleaseVersion '0.2.0'
    Invoke-FixtureGit tag -a v0.2.0 -m 'pilot'
    Assert-ReleaseVersion '0.2.0'
    Invoke-FixtureGit commit --allow-empty -m 'docs: update guide'
    Assert-ReleaseVersion '0.2.1'
    Invoke-FixtureGit commit --allow-empty -m 'fix(cli): keep null values'
    Assert-ReleaseVersion '0.2.1'
    Invoke-FixtureGit commit --allow-empty -m 'feat(cli): add command'
    Invoke-FixtureGit commit --allow-empty -m 'chore: update examples'
    Assert-ReleaseVersion '0.3.0'
    Invoke-FixtureGit commit --allow-empty -m 'fix!: remove old contract'
    Assert-ReleaseVersion '1.0.0'
    Invoke-FixtureGit tag v1.0.0
    Invoke-FixtureGit commit --allow-empty -m 'refactor(api): simplify' -m 'BREAKING CHANGE: require version'
    Assert-ReleaseVersion '2.0.0'
    Invoke-FixtureGit tag v2.0.0
    Invoke-FixtureGit commit --allow-empty -m 'feat(cli)!: replace manifest'
    Assert-ReleaseVersion '3.0.0'
    Invoke-FixtureGit tag v3.0.0
    Invoke-FixtureGit commit --allow-empty -m 'fix: change format' -m 'BREAKING-CHANGE: incompatible'
    Assert-ReleaseVersion '4.0.0'
    $shallow = Join-Path $folder.FullName shallow
    Invoke-FixtureGit clone -q --depth 1 --no-local $repo $shallow
    try {
        $null = & $versionScript -Repository $shallow
        throw 'Accepted shallow history'
    } catch {
        if ($_.Exception.Message -notlike '*requires full history*') { throw }
    }
} finally {
    $parent = (Resolve-Path "$root/.build").Path
    if ($folder.Parent.FullName -eq $parent -and $folder.Name -like 'version-*') {
        Remove-Item -LiteralPath $folder.FullName -Recurse -Force
    }
}
Write-Output 'Verified tag selection, release increments and shallow history rejection.'
