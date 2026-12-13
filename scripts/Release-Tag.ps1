#Requires -Version 7.4
# The protected job emits a signed Git object. A maintainer can verify it
# against an independent artifact download before granting it a public ref.
[CmdletBinding(DefaultParameterSetName='Check')]
param(
    [Parameter(Mandatory)][string]$Directory,
    [Parameter(Mandatory)][string]$TagFile,
    [Parameter(ParameterSetName='Sign', Mandatory)][switch]$Sign,
    [Parameter(ParameterSetName='Promote', Mandatory)][switch]$Promote
)
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
$commit = git rev-parse --verify HEAD
$version = & "$PSScriptRoot/get-version.ps1" -Repository $PWD.Path
$tag = "v$version"
if (git status --porcelain --untracked-files=no) { throw 'Tracked files changed.' }
if ($Sign -and ($env:CI_COMMIT_REF_PROTECTED -ne 'true' -or $env:CI_COMMIT_BRANCH -ne 'main' -or
    $env:CI_COMMIT_SHA -cne $commit -or $env:CI_ENVIRONMENT_NAME -ne 'release-signing')) {
    throw 'Signing requires the protected main job at the current commit.'
}
$names = [string[]]@(
    "devpossible-ldl-$version.tgz", 'ldl-darwin-amd64', 'ldl-darwin-arm64',
    'ldl-linux-amd64', 'ldl-linux-arm64', 'ldl-windows-amd64.exe', 'ldl-windows-arm64.exe'
)
$lines = foreach ($name in $names) {
    $file = Get-Item -LiteralPath (Join-Path $Directory $name)
    if ($file.LinkType -or !$file.Length) { throw "Invalid release file $name" }
    "$((Get-FileHash -LiteralPath $file.FullName).Hash.ToLowerInvariant())  $name"
}
$bytes = [Text.Encoding]::UTF8.GetBytes(($lines -join "`n") + "`n")
$digest = [Convert]::ToHexString([Security.Cryptography.SHA256]::HashData($bytes)).ToLowerInvariant()
# A merged /usr can expose the same executable under both /bin and /usr/bin.
$ssh = (Get-Command ssh-keygen -CommandType Application | Select-Object -First 1).Source.Replace('\','/')
$signers = (Resolve-Path .github/ci-release-signers).Path.Replace('\','/')
if ($Sign) {
    if (!$env:LDL_TAG_SIGNING_KEY_B64) { throw 'Missing protected tag signing key.' }
    if (git tag -l $tag) { throw "$tag already exists." }
    $temp = [IO.Directory]::CreateTempSubdirectory('ldl-sign-')
    $key = Join-Path $temp.FullName 'key'
    try {
        if ($IsWindows) {
            $acl = Get-Acl -LiteralPath $temp.FullName
            $acl.SetAccessRuleProtection($true, $false)
            $account = [Security.Principal.WindowsIdentity]::GetCurrent().User
            $acl.AddAccessRule([Security.AccessControl.FileSystemAccessRule]::new(
                $account, 'FullControl', 'ContainerInherit,ObjectInherit', 'None', 'Allow'))
            Set-Acl -LiteralPath $temp.FullName -AclObject $acl
        }
        [IO.File]::WriteAllBytes($key, [Convert]::FromBase64String($env:LDL_TAG_SIGNING_KEY_B64))
        $env:LDL_TAG_SIGNING_KEY_B64 = $null
        if (!$IsWindows) { [IO.File]::SetUnixFileMode($key, [IO.UnixFileMode]384) }
        git -c 'user.name=LDL Release CI' -c 'user.email=release-ci@ldlspec.com' `
            -c gpg.format=ssh -c "gpg.ssh.program=$ssh" -c "user.signingkey=$key" `
            tag -s $tag $commit -m "Logic Definition Library $tag" -m "Release-SHA256: $digest"
        git cat-file tag "refs/tags/$tag" > $TagFile
    } finally {
        if ([IO.File]::Exists($key)) { [IO.File]::Delete($key) }
        $temp.Delete()
    }
}
$object = git hash-object -t tag -w -- $TagFile
git -c "gpg.ssh.program=$ssh" -c "gpg.ssh.allowedSignersFile=$signers" verify-tag $object
$body = @(git cat-file tag $object)
if ($body[0] -cne "object $commit" -or $body[1] -cne 'type commit' -or
    $body[2] -cne "tag $tag" -or $body[7] -cne "Release-SHA256: $digest") {
    throw 'Signed tag does not match the commit, version or package digest.'
}
Write-Output "Verified $tag $object for $commit and SHA-256 $digest"
if ($Promote) {
    $tip = (git ls-remote --exit-code origin refs/heads/main).Split()[0]
    if ($tip -cne $commit) { throw 'Release commit is no longer main.' }
    git push origin "${object}:refs/tags/$tag"
    git fetch origin "refs/tags/${tag}:refs/tags/$tag"
}
