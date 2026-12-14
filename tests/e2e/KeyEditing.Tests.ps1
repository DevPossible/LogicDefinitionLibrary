# Exercise the executable over both argument and stdio boundaries in an isolated draft.
$ErrorActionPreference = 'Stop'
$root = (Resolve-Path "$PSScriptRoot/../..").Path
$dir = Join-Path $root ".build/keys-$([guid]::NewGuid())"
$null = New-Item -ItemType Directory -Path $dir
$file = Join-Path $dir 'draft with spaces.ton'
$exe = $env:LDL_CLI
$prefix = @()
if (-not $exe) {
    $exe = 'go'
    $prefix = @('-C', $root, 'run', '.')
}
try {
    Copy-Item -LiteralPath "$root/docs/examples/round.ldl.ton" -Destination $file
    $add = & $exe @prefix add $file requirement R3 --before RQ1 --text 'Check zero with #RQ1.' --case-id zero --arg-number 0 --arg-number 1 --result-number 0
    $result = $add | ConvertFrom-Json
    if ($LASTEXITCODE -or $result.key -cne 'RQ3' -or $result.originalSpecVersion -cne '1.0' -or
        $result.specVersion -cne '1.1') { throw 'Unexpected allocation or spec version.' }
    $preview = & $exe @prefix reissue-keys $file | ConvertFrom-Json
    if ($LASTEXITCODE -or $preview.mapping.RQ3 -cne 'RQ1') { throw 'Unexpected reissue preview.' }
    $requests = @(
        @{ jsonrpc = '2.0'; id = 1; method = 'initialize'; params = @{
            protocolVersion = '2025-06-18'; capabilities = @{}; clientInfo = @{ name = 'fixture'; version = '1' }
        } }
        @{ jsonrpc = '2.0'; method = 'notifications/initialized' }
        @{ jsonrpc = '2.0'; id = 2; method = 'tools/call'; params = @{
            name = 'ldl_reissue_keys'; arguments = @{ apply = $true; ifSha256 = $preview.sha256 }
        } }
    )
    $messages = $requests | ForEach-Object { ConvertTo-Json -InputObject $_ -Depth 8 -Compress }
    $responses = @($messages | & $exe @prefix mcp --file $file --stdio)
    if ($LASTEXITCODE -or $responses.Count -ne 2) { throw 'Unexpected MCP transcript.' }
    $reply = $responses[1] | ConvertFrom-Json
    if ($reply.error -or $reply.result.isError -or $reply.id -ne 2) { throw 'MCP reissue failed.' }
    $actual = (Get-FileHash -LiteralPath $file -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($actual -cne $preview.newSha256) { throw 'MCP bytes differ from the CLI preview.' }
    $doc = & $exe @prefix read $file | ConvertFrom-Json
    if ($LASTEXITCODE -or $doc.specVersion -cne '1.1' -or $doc.rules.R3 -cne 'Check zero with #RQ2.' -or
        $doc.cases[-1].source -cne '#RQ1' -or $doc.cases[0].rule -cne '#RQ2') {
        throw 'Reissue changed the source of a test.'
    }
    Write-Output 'Verified CLI property arguments, MCP key reissue, source links and exact bytes.'
} finally {
    if (Test-Path -LiteralPath $file) { Remove-Item -LiteralPath $file }
    [System.IO.Directory]::Delete($dir)
}
