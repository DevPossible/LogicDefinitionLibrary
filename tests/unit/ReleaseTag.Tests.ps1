# Verify real Git signatures and a changed digest with an ephemeral fixture key.
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
$root = (Resolve-Path "$PSScriptRoot/../..").Path
$scriptPath = "$root/scripts/Release-Tag.ps1"
$fixture = New-Item -ItemType Directory -Path "$root/.build/tag-test-$([guid]::NewGuid())"
$settings = 'CI_COMMIT_REF_PROTECTED','CI_COMMIT_BRANCH','CI_COMMIT_SHA','CI_ENVIRONMENT_NAME','LDL_TAG_SIGNING_KEY_B64'
$saved = @{}
foreach ($name in $settings) { $saved[$name] = [Environment]::GetEnvironmentVariable($name) }
Push-Location $fixture.FullName
try {
    git init -q
    git -c user.name=Fixture -c user.email=test@example.invalid -c commit.gpgSign=false -c core.hooksPath=disabled commit --allow-empty -qm 'test: fixture'
    $null = New-Item -ItemType Directory -Path .github,dist
    ssh-keygen -t ed25519 -N '' -q -f fixture-key
    $public = (Get-Content fixture-key.pub).Split(' ')[0..1] -join ' '
    Set-Content .github/ci-release-signers "fixture $public"
    foreach ($file in 'ldl-windows-arm64.exe','ldl-windows-amd64.exe','ldl-darwin-arm64','ldl-darwin-amd64','ldl-linux-arm64','ldl-linux-amd64','devpossible-ldl-0.2.0.tgz') {
        Set-Content -LiteralPath "dist/$file" -Value $file
    }
    $env:CI_COMMIT_SHA = git rev-parse HEAD
    $env:CI_COMMIT_BRANCH = 'main'
    $env:CI_COMMIT_REF_PROTECTED = 'false'
    $env:CI_ENVIRONMENT_NAME = 'release-signing'
    $env:LDL_TAG_SIGNING_KEY_B64 = [Convert]::ToBase64String([IO.File]::ReadAllBytes((Resolve-Path fixture-key)))
    try {
        & $scriptPath -Directory dist -TagFile signed.tag -Sign
        throw 'Accepted unprotected job'
    } catch { if ($_.Exception.Message -notlike '*requires the protected*') { throw } }
    $env:CI_COMMIT_REF_PROTECTED = 'true'
    $null = & $scriptPath -Directory dist -TagFile signed.tag -Sign
    $null = & $scriptPath -Directory dist -TagFile signed.tag
    Add-Content dist/ldl-linux-amd64 'changed'
    try {
        & $scriptPath -Directory dist -TagFile signed.tag
        throw 'Accepted changed artifact'
    } catch { if ($_.Exception.Message -notlike '*does not match*') { throw } }
    Write-Output 'Verified CI signing, protected-ref check and rejection of changed artifacts.'
} finally {
    Pop-Location
    foreach ($name in $settings) { [Environment]::SetEnvironmentVariable($name, $saved[$name]) }
    if ($fixture.Parent.FullName -eq (Resolve-Path "$root/.build").Path -and $fixture.Name -like 'tag-test-*') {
        Remove-Item -LiteralPath $fixture.FullName -Recurse -Force
    }
}
