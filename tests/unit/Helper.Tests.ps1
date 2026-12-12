$ErrorActionPreference = 'Stop'
$cli = Join-Path $PSScriptRoot '../../src/ldl.ps1'
if (((& $cli help) -join ' ') -notmatch 'pilot') { throw 'Missing help.' }
if ((& $cli version) -notmatch '^\d+\.\d+\.\d+$') { throw 'Missing version.' }
$plan = & $cli plan | ConvertFrom-Json
if ($plan.generate.Count -ne 3 -or 'sales.reviews.summary' -cnotin $plan.generate) { throw 'Unexpected CLI plan.' }
$output = Join-Path $PSScriptRoot "../../.build/cli-$([guid]::NewGuid())"
try {
    $null = & $cli translate -OutputDirectory $output
    $null = & $cli check -OutputDirectory $output
    try {
        $null = & $cli translate -OutputDirectory $output
        throw 'Existing folder accepted.'
    } catch { if ($_.Exception.Message -notlike '*new directory*') { throw } }
    try {
        $null = & $cli check
        throw 'Missing folder accepted.'
    } catch { if ($_.Exception.Message -notlike '*Specify -OutputDirectory*') { throw } }
    $file = Join-Path $output 'reviews.feature'
    Set-Content -LiteralPath $file -Value 'local edit' -NoNewline
    try {
        $null = & $cli check -OutputDirectory $output
        throw 'Edit accepted.'
    } catch { if ($_.Exception.Message -notlike '*Missing or changed*') { throw } }
    if ((Get-Content -LiteralPath $file -Raw) -cne 'local edit') { throw 'Local edit overwritten.' }
} finally {
    if (Test-Path -LiteralPath $output) {
        foreach ($name in 'implementation.md','reviews.feature') {
            $path = Join-Path $output $name
            if (Test-Path -LiteralPath $path) { Remove-Item -LiteralPath $path }
        }
        [IO.Directory]::Delete($output)
    }
}
Write-Output 'Verified helper plan, translation, read-only checks and error paths.'
