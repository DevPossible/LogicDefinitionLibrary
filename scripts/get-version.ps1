#Requires -Version 7.0
# Print a single repository version. Example library pins are independent.
[CmdletBinding()]
param([string]$Repository = (Split-Path $PSScriptRoot -Parent))
$ErrorActionPreference = 'Stop'

function Read-ReleaseGit {
    $result = git -C $Repository @args
    if ($LASTEXITCODE -ne 0) { throw "Cannot inspect Git history in $Repository." }
    $result
}

if ((Read-ReleaseGit rev-parse --is-shallow-repository) -ne 'false') {
    throw 'Release calculation requires full history. Fetch tags and unshallow the repository.'
}
$head = Read-ReleaseGit rev-parse --verify HEAD
$tags = @(Read-ReleaseGit tag --merged HEAD --sort=-version:refname |
    Where-Object { $_ -cmatch '^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$' })
if (!$tags.Count) { return '0.2.0' }
$tag = $tags[0]
$version = [version]$tag.Substring(1)
if ((Read-ReleaseGit rev-parse "refs/tags/$tag^{commit}") -eq $head) {
    return $version.ToString()
}

$bump = 'patch'
$messages = (Read-ReleaseGit log --no-merges --format=%B%x00 "refs/tags/$tag..HEAD") -join "`n"
foreach ($message in $messages.Split([char]0)) {
    $message = $message.Trim()
    if ($message -cmatch '^[a-z]+(?:\([^\r\n()]+\))?!: ' -or
        $message -cmatch '(?m)^BREAKING[ -]CHANGE: .+') {
        $bump = 'major'
        break
    }
    if ($message -cmatch '^feat(?:\([^\r\n()]+\))?: ') { $bump = 'minor' }
}
Write-Verbose "$bump increment since $tag"
switch ($bump) {
    'major' { "$($version.Major + 1).0.0" }
    'minor' { "$($version.Major).$($version.Minor + 1).0" }
    'patch' { "$($version.Major).$($version.Minor).$($version.Build + 1)" }
}
