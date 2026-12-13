# Keep the proposed CLI example aligned with the two reviewed local snapshots.
$ErrorActionPreference = 'Stop'
$examples = Join-Path $PSScriptRoot '../../docs/examples'
$manifest = & "$PSScriptRoot/../../docs/examples/Read-Ldl.ps1" "$examples/discount.consumer.ton" | ConvertFrom-Json
if ($manifest.format -cne 'ldl-consumer-draft/1' -or $manifest.target -cne 'pricing' -or
    $manifest.roots.Count -ne 1 -or $manifest.roots[0] -cne 'example/discount@1.0.0#discount') {
    throw 'Unexpected draft pricing request.'
}

$paths = @('discount.ldl.ton', 'round.ldl.ton')
if ($manifest.sources.Count -ne $paths.Count) { throw 'Expected two pinned pricing sources.' }
$keys = foreach ($path in $paths) {
    $pins = @($manifest.sources | Where-Object path -CEQ $path)
    if ($pins.Count -ne 1) { throw "Expected one source for $path." }
    $file = Join-Path $examples $path
    if ($pins[0].sha256 -cne (Get-FileHash -LiteralPath $file -Algorithm SHA256).Hash.ToLowerInvariant()) {
        throw "Source digest mismatch for $path. Review the snapshot before changing its pin."
    }
    $document = & "$PSScriptRoot/../../docs/examples/Read-Ldl.ps1" $file | ConvertFrom-Json
    if ($document.id -cne $pins[0].id -or $document.version -cne $pins[0].version) {
        throw "Source identity mismatch for $path."
    }
    foreach ($case in $document.cases) { "$($document.id)@$($document.version)/$($case.id)" }
}
if ($keys.Count -ne 15 -or ($keys | Sort-Object -Unique -CaseSensitive).Count -ne 15 -or
    'example/discount@1.0.0/tie' -cnotin $keys -or 'example/round@1.0.0/tie' -cnotin $keys) {
    throw 'Expected 15 distinct pricing cases, including both tie cases.'
}
Write-Output "Checked pricing manifest pins and $($keys.Count) case identities (fixture only)."
