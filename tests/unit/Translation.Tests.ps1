# Compare published cases with generated tags, including cases outside the default selection.
$ErrorActionPreference = 'Stop'
$examples = Join-Path $PSScriptRoot '../../docs/examples'
$translate = Join-Path $examples 'Convert-ReviewLibrary.ps1'
$library = & "$PSScriptRoot/../../docs/examples/Read-Ldl.ps1" "$examples/reviews.ldl.ton" | ConvertFrom-Json
$members = $library.domain.definitions.reviews.definitions
$files = & $translate
$feature = $files['reviews.feature']
if ($feature -match 'editNote|recordApproval' -or $files['implementation.md'] -match 'RecordApproval') {
    throw 'Unselected writers were included.'
}
$null = & $translate -OutputDirectory "$examples/generated" -Check
$null = & $translate -OutputDirectory "$examples/generated" -Check
$consumer = & "$PSScriptRoot/../../docs/examples/Read-Ldl.ps1" "$examples/consumer.ton" | ConvertFrom-Json
$consumer.roots = @($members.PSObject.Properties.Name | ForEach-Object { "sales.reviews.$_" })
$db = $consumer.bindings.'sales.ordersDb'
$db.allow[0].columns += 'revision'
$db.allow += $members.editNote.access[1]
$db.allow += $members.recordApproval.access[0]
$db.denyEffects = @()
$testFolder = New-Item -Path "$PSScriptRoot/../../.build/translation-$([guid]::NewGuid())" -ItemType Directory
$manifest = Join-Path $testFolder.FullName 'all.ton'
$generated = Join-Path $testFolder.FullName 'reviews.feature'
$brief = Join-Path $testFolder.FullName 'implementation.md'
try {
    $consumer | ConvertTo-Json -Depth 12 | Set-Content -LiteralPath $manifest
    $null = & $translate -Manifest $manifest -OutputDirectory $testFolder.FullName
    $text = Get-Content $generated -Raw
    foreach ($member in $members.PSObject.Properties) {
        foreach ($case in $member.Value.cases) {
            $tag = "@sales.reviews.$($member.Name).$($case.id) "
            if ([regex]::Matches($text, [regex]::Escape($tag)).Count -ne 1) { throw "Incorrect tag count for $tag" }
        }
    }
    $changed = $text.Replace('Then the result equals null', 'Then the result equals 0')
    Set-Content -LiteralPath $generated -Value $changed -NoNewline
    try {
        $null = & $translate -Manifest $manifest -OutputDirectory $testFolder.FullName -Check
        throw 'Modified output was accepted.'
    } catch {
        if (!$_.Exception.Message.Contains('Missing or changed LDL artifact')) { throw }
    }
    if ((Get-Content $generated -Raw) -cne $changed) { throw 'Check mode overwrote local edits.' }
} finally {
    foreach ($file in $manifest, $generated, $brief) {
        if (Test-Path -LiteralPath $file) { Remove-Item -LiteralPath $file }
    }
    [IO.Directory]::Delete($testFolder.FullName)
}
Write-Output 'Verified generated case identities, selection and read-only drift detection.'
