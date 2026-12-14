# Compare a long-lived MCP design session with the same individual CLI edits.
[CmdletBinding()]
param(
    [Parameter(Mandatory)] [string] $CLI,
    [ValidateRange(1, 4999)] [int] $Count = 500
)
$ErrorActionPreference = 'Stop'
$exe = (Resolve-Path -LiteralPath $CLI).Path
$dir = Join-Path ([IO.Path]::GetTempPath()) "ldl-measure-$([guid]::NewGuid())"
$null = New-Item -ItemType Directory -Path $dir
$draft = Join-Path $dir 'session.ton'
$single = Join-Path $dir 'single.ton'
$other = Join-Path $dir 'untouched.ton'
$server = $null

function New-MeasurementProcess([string[]] $Arguments) {
    $start = [Diagnostics.ProcessStartInfo]::new($exe)
    $start.UseShellExecute = $false
    $start.CreateNoWindow = $true
    $start.RedirectStandardInput = $true
    $start.RedirectStandardOutput = $true
    $start.RedirectStandardError = $true
    foreach ($arg in $Arguments) { $start.ArgumentList.Add($arg) }
    [Diagnostics.Process]::Start($start)
}

function Send-MeasurementRequest($Request) {
    $server.StandardInput.WriteLine(($Request | ConvertTo-Json -Depth 10 -Compress))
    if (!$Request.id) { return }
    $line = $server.StandardOutput.ReadLineAsync().WaitAsync([TimeSpan]::FromMinutes(2)).GetAwaiter().GetResult()
    if (!$line) { throw 'MCP disconnected' }
    $reply = $line | ConvertFrom-Json
    if ($reply.error -or $reply.result.isError -or $reply.id -ne $Request.id) { throw $line }
    $script:maxBytes = [Math]::Max($script:maxBytes, [Text.Encoding]::UTF8.GetByteCount($line))
    $reply.result
}

function Invoke-MeasurementTool($Id, $Name, $Arguments) {
    Send-MeasurementRequest @{ jsonrpc = '2.0'; id = $Id; method = 'tools/call'; params = @{
        name = "ldl_$Name"; arguments = $Arguments
    } }
}

function Get-MeasurementSummary([double[]] $Times) {
    [array]::Sort($Times)
    @{
        medianMs = $Times[[int][Math]::Floor($Times.Length / 2)]
        p95Ms = $Times[[int][Math]::Ceiling(0.95 * $Times.Length) - 1]
        totalMs = ($Times | Measure-Object -Sum).Sum
    }
}

try {
    $lines = @(
        '{'
        '  specVersion = "1.0",'
        '  format = "ldl-governance-draft/1",'
        '  id = "example/measure", version = "1.0.0",'
        '  license = "illustrative-only", status = "Draft",'
        '  tenets = {}, doctrines = {}, decisions = {}, guidance = {},'
        '  policies = {'
        foreach ($i in 1..4999) {
            "    P$i = {"
            "      requirement = `"Audit changes to record $i.`","
            '      appliesTo = ['
            '        "userEdits",'
            "        `"record$i`""
            '      ],'
            '      requires = ['
            '        "auditSystem"'
            '      ]'
            if ($i -eq 4999) { '    }' } else { '    },' }
        }
        '  },'
        '  guidanceSets = { sample = ["P1"] }'
        '}'
    )
    if ($lines.Count -ne 50000) { throw 'Unexpected fixture size' }
    [IO.File]::WriteAllLines($draft, [string[]]$lines)
    Copy-Item -LiteralPath $draft -Destination $single
    Copy-Item -LiteralPath $draft -Destination $other
    $before = (Get-FileHash -LiteralPath $other).Hash
    $script:maxBytes = 0
    $clock = [Diagnostics.Stopwatch]::StartNew()
    $server = New-MeasurementProcess @('mcp', '--stdio', '--file', $draft, '--file', $other)
    $null = Send-MeasurementRequest @{ jsonrpc = '2.0'; id = 1; method = 'initialize'; params = @{ protocolVersion = '2025-06-18' } }
    Send-MeasurementRequest @{ jsonrpc = '2.0'; method = 'notifications/initialized' }
    $cold = $clock.Elapsed.TotalMilliseconds
    $queries = foreach ($i in 1..51) {
        $clock.Restart()
        $result = Invoke-MeasurementTool ($i + 1) 'get' @{ file = $draft; kind = 'policy'; id = "P$i" }
        if ([Text.Encoding]::UTF8.GetByteCount($result.content[0].text) -gt 4096) { throw 'Unbounded entity reply' }
        $clock.Elapsed.TotalMilliseconds
    }
    $edits = foreach ($i in 1..$Count) {
        $clock.Restart()
        $null = Invoke-MeasurementTool ($i + 100) 'update' @{
            file = $draft; kind = 'policy'; id = "P$i"; properties = @{ requirement = "Audit every change to record $i." }
        }
        if ($i % 50 -eq 0) { Write-Verbose "MCP $i of $Count" }
        $clock.Elapsed.TotalMilliseconds
    }
    $clock.Restart()
    $null = Invoke-MeasurementTool 6000 'save_all' @{}
    $save = $clock.Elapsed.TotalMilliseconds
    $server.Refresh()
    $peak = $server.PeakWorkingSet64
    $server.StandardInput.Close()
    if (!$server.WaitForExit(10000) -or $server.ExitCode) { throw 'MCP shutdown failed' }
    $individual = foreach ($i in 1..$Count) {
        $clock.Restart()
        $process = New-MeasurementProcess @('update', $single, 'policy', "P$i", '--requirement', "Audit every change to record $i.")
        try {
            $null = $process.StandardOutput.ReadToEnd()
            $process.WaitForExit()
            if ($process.ExitCode) { throw $process.StandardError.ReadToEnd() }
        } finally { $process.Dispose() }
        if ($i % 50 -eq 0) { Write-Verbose "CLI $i of $Count" }
        $clock.Elapsed.TotalMilliseconds
    }
    if ((Get-FileHash -LiteralPath $draft).Hash -cne (Get-FileHash -LiteralPath $single).Hash -or
        (Get-FileHash -LiteralPath $other).Hash -cne $before) { throw 'Unexpected saved bytes' }
    [ordered]@{
        lines = $lines.Count; bytes = (Get-Item -LiteralPath $draft).Length; edits = $Count
        handshakeMs = $cold; indexAndGetMs = $queries[0]; warmGet = Get-MeasurementSummary $queries[1..50]
        mcp = Get-MeasurementSummary $edits; saveMs = $save; cli = Get-MeasurementSummary $individual
        peakServerBytes = $peak; largestReplyBytes = $script:maxBytes
    } | ConvertTo-Json
} finally {
    if ($server) {
        if (!$server.HasExited) { $server.Kill() }
        $server.Dispose()
    }
    foreach ($path in @($draft, $single, $other)) {
        if (Test-Path -LiteralPath $path) { Remove-Item -LiteralPath $path }
    }
    [IO.Directory]::Delete($dir)
}
