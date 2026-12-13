#requires -Version 7.4
[CmdletBinding()]
param([Parameter(Mandatory)][string]$Cli)

$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
$Cli = (Resolve-Path $Cli).Path
$repo = Split-Path $PSScriptRoot
$work = (New-Item -ItemType Directory -Force "$repo/.build/portability-$([guid]::NewGuid())").FullName
$fixtures = "$repo/docs/examples"
$manifest = "$work/discount.consumer.json"
$out = "$work/pricing"
$files = 'discount.consumer.json', 'round.ldl.json', 'discount.ldl.json'

function Assert-Rejected([string]$Pattern, [string]$Tool, [string[]]$Arguments) {
    $PSNativeCommandUseErrorActionPreference = $false
    $message = (& $Tool @Arguments 2>&1 | Out-String)
    if ($LASTEXITCODE -eq 0 -or $message -notmatch $Pattern) {
        throw "Expected '$Pattern' from $Tool. Received $message"
    }
}

function Get-Digest([string]$Path) {
    (Get-FileHash -LiteralPath $Path).Hash.ToLowerInvariant()
}

function Get-Snapshot {
    $paths = @($files | ForEach-Object { "$work/$_" }) + @(Get-ChildItem $out -File | Sort-Object Name | ForEach-Object FullName)
    ($paths | ForEach-Object { "$(Split-Path $_ -Leaf)=$(Get-Digest $_)" }) -join ','
}

function Restore-Inputs {
    foreach ($name in $files) { Copy-Item "$fixtures/$name" $work -Force }
}

function Test-Consumers([string]$Policy, [switch]$Mutate) {
    & $Cli verify --manifest $manifest --out $out --locked --offline | Out-Host
    $resolved = "$out/resolved.json"
    $net = dotnet ./bin/Consumer.dll $resolved $Policy | ConvertFrom-Json
    $js = node ./consumer.mjs $resolved $Policy | ConvertFrom-Json
    foreach ($result in $net, $js) {
        if ($result.cases -ne 15 -or $result.pairs -ne 50601 -or $result.sha256 -notmatch '^[0-9a-f]{64}$') {
            throw 'Incomplete consumer run'
        }
    }
    if ($net.sha256 -ne $js.sha256) { throw 'Sweep results disagree' }
    if ($Mutate) {
        Assert-Rejected 'example/round/tie failed' dotnet @('./bin/Consumer.dll', $resolved, 'even')
        Assert-Rejected 'example/round/tie failed' node @('./consumer.mjs', $resolved, 'even')
    }
    Write-Host "Both consumers passed ($Policy), $($js.cases) cases, $($js.pairs) pairs, $($js.sha256)"
    $js.sha256
}

# Synthetic runtime metadata only. The draft CLI has no native dependency resolver.
function Get-Platforms($Paths) {
    $allowed = $Paths[0].platforms
    foreach ($edge in $Paths) {
        $allowed = @($allowed | Where-Object { $_ -in $edge.platforms })
    }
    if (!$allowed.Count) { throw "Incompatible paths: $($Paths.path -join ', ')" }
    $allowed
}

$paths = @(
    @{ path = 'checkout -> receipt -> print.dll'; platforms = @('windows-x64') }
    @{ path = 'checkout -> loyalty -> mobile.aar'; platforms = @('android-arm64') }
)
try {
    Get-Platforms $paths
    throw 'Missed platform conflict'
} catch {
    if (!$_.Exception.Message.Contains($paths[0].path) -or !$_.Exception.Message.Contains($paths[1].path)) { throw }
    Write-Host $_.Exception.Message
}
$paths[1].platforms += 'windows-x64'
if ((@(Get-Platforms $paths) -join ',') -ne 'windows-x64') { throw 'Wrong platform intersection' }

Push-Location $work
try {
    foreach ($run in 1, 2) {
        $dir = New-Item -ItemType Directory "$work/build-$run"
        Copy-Item "$repo/experiments/portability/*" $dir
        Restore-Inputs
        Push-Location $dir
        try {
            dotnet build Consumer.csproj -o bin --nologo -v quiet | Out-Host
            $out = "$dir/pricing"
            & $Cli translate --manifest $manifest --out $out
            $digest = Test-Consumers up -Mutate
            if ($run -eq 1) {
                $original = Get-Snapshot
                $baseline = $digest
            } elseif ((Get-Snapshot) -ne $original -or $baseline -ne $digest) {
                throw 'Clean rebuild changed inputs, output or results'
            }
        } finally { Pop-Location }
    }

    foreach ($file in "$out/implementation.md", "$work/round.ldl.json") {
        $before = [IO.File]::ReadAllBytes($file)
        [IO.File]::AppendAllText($file, ' ')
        $tampered = Get-Snapshot
        $pattern = if ($file.EndsWith('.md')) { 'changed output' } else { 'SHA-256 mismatch' }
        Assert-Rejected $pattern $Cli @('verify', '--manifest', $manifest, '--out', $out, '--locked', '--offline')
        if ((Get-Snapshot) -ne $tampered) { throw "Verification overwrote $file" }
        [IO.File]::WriteAllBytes($file, $before)
    }

    $consumer = Get-Content $manifest -Raw | ConvertFrom-Json -AsHashtable
    $other = (Get-Content discount.ldl.json -Raw).Replace('example/discount', 'example/other')
    Set-Content other.ldl.json $other -NoNewline
    $consumer.roots += 'example/other@1.0.0#discount'
    $consumer.sources += @{
        id = 'example/other'; version = '1.0.0'; path = 'other.ldl.json'; sha256 = Get-Digest other.ldl.json
    }
    $consumer | ConvertTo-Json -Depth 12 | Set-Content $manifest
    $plan = & $Cli plan --manifest $manifest | ConvertFrom-Json
    $trace = & $Cli explain example/round --manifest $manifest
    $child = 'example/round@1.0.0#nearest'
    if (@($plan.nodes | Where-Object key -eq $child).Count -ne 1) { throw 'Expected one shared node' }
    foreach ($root in $consumer.roots) {
        if ("$root -> $child" -notin $trace) { throw "Missing chain for $root" }
    }
    $consumer.sources += @{
        id = 'example/round'; version = '2.0.0'; path = 'round-v2.json'; sha256 = '0' * 64
    }
    $consumer | ConvertTo-Json -Depth 12 | Set-Content $manifest
    Assert-Rejected 'conflicting pins.*round.ldl.json.*round-v2.json' $Cli @('translate', '--manifest', $manifest, '--out', 'conflict')
    if (Test-Path conflict) { throw 'Conflict generated output' }

    Restore-Inputs
    $consumer = (Get-Content $manifest -Raw).Replace('1.0.0', '2.0.0') | ConvertFrom-Json -AsHashtable
    foreach ($pin in $consumer.sources) {
        $library = Get-Content $pin.path -Raw | ConvertFrom-Json -AsHashtable
        $library.version = '2.0.0'
        if ($pin.id -eq 'example/round') {
            $library.rules.R1 = $library.rules.R1.Replace('the larger integer', 'the even integer')
        } else {
            $library.dependencies[0].version = '2.0.0'
        }
        foreach ($test in $library.cases) { if ($test.id -eq 'tie') { $test.result = 0 } }
        $library | ConvertTo-Json -Depth 12 | Set-Content $pin.path
        $pin.sha256 = Get-Digest $pin.path
    }
    $consumer | ConvertTo-Json -Depth 12 | Set-Content $manifest
    Push-Location $dir
    try {
        $out = "$dir/candidate"
        & $Cli translate --manifest $manifest --out $out
        if ((Test-Consumers even) -eq $baseline) { throw 'Tie change had no effect' }
        Restore-Inputs
        $out = "$dir/pricing"
        if ((Get-Snapshot) -ne $original -or (Test-Consumers up) -ne $baseline) { throw 'Rollback failed' }
    } finally { Pop-Location }
    Write-Host 'Rebuild, mutation, tampering, graph, upgrade and rollback checks passed.'
} finally { Pop-Location }
