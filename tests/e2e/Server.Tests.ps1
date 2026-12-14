# Verify the launcher's lifetime and the server independently over HTTP.
$ErrorActionPreference = 'Stop'
$root = (Resolve-Path "$PSScriptRoot/../..").Path
$exe = $env:LDL_CLI
$file = (Resolve-Path "$root/docs/examples/round.ldl.ton").Path
if (-not $exe) {
    $exe = Join-Path $root ".build/ldl-test-$([guid]::NewGuid()).exe"
    go -C $root build -o $exe .
    if ($LASTEXITCODE) { throw 'Cannot build the CLI.' }
}
try {
    foreach ($mode in @('foreground','background','folder','recursive','files')) {
        $background = $mode -ne 'foreground'
        $scope = switch ($mode) {
            'folder' { '--folder', "$root/docs/examples" }
            'recursive' { '--folder', "$root/docs/examples", '--recursive' }
            'files' { '--file', $file, '--file', "$root/docs/examples/discount.ldl.ton" }
            default { '--file', $file }
        }
        $start = [Diagnostics.ProcessStartInfo]::new($exe)
        $start.UseShellExecute = $false
        $start.CreateNoWindow = $true
        $start.RedirectStandardOutput = $true
        $start.RedirectStandardInput = $true
        $start.ArgumentList.Add('mcp')
        foreach ($arg in $scope) { $start.ArgumentList.Add($arg) }
        if ($background) { $start.ArgumentList.Add('--background') }
        $launcher = [Diagnostics.Process]::Start($start)
        $server = $null
        $details = $null
        try {
            $launcher.StandardInput.Close()
            $line = $launcher.StandardOutput.ReadLineAsync().WaitAsync([timespan]::FromSeconds(15)).GetAwaiter().GetResult()
            $details = $line | ConvertFrom-Json
            if (!$details.pid -or $details.transport -ne 'streamable-http' -or $file -notin $details.files.path -or
                $details.url -notmatch '^http://127\.0\.0\.1:\d+/mcp$') { throw 'Invalid details.' }
            $server = [Diagnostics.Process]::GetProcessById($details.pid)
            if ($background) {
                if (!$launcher.WaitForExit(5000) -or $launcher.ExitCode -or $launcher.Id -eq $server.Id) {
                    throw 'Background launcher did not hand off to an independent server.'
                }
            } elseif ($launcher.Id -ne $server.Id -or $launcher.HasExited) { throw 'Foreground launcher returned.' }
            $token = [IO.File]::ReadAllText($details.tokenFile)
            if (!$token -or $line.Contains($token)) { throw 'Invalid credential handling.' }
            $headers = @{Authorization = "Bearer $token"; Accept = 'application/json, text/event-stream'}
            $params = @{Method='Post'; Uri=$details.url; Headers=$headers; ContentType='application/json'; TimeoutSec=5}
            $reply = Invoke-RestMethod @params -Body '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"fixture","version":"1"}}}'
            if ($reply.result.protocolVersion -ne $details.protocolVersion) { throw 'Initialization failed.' }
            $null = Invoke-RestMethod @params -Body '{"jsonrpc":"2.0","method":"notifications/initialized"}'
            $reply = Invoke-RestMethod @params -Body '{"jsonrpc":"2.0","id":2,"method":"tools/list"}'
            if ('ldl_reissue_keys' -notin $reply.result.tools.name) { throw 'Tool missing.' }
            $reply = Invoke-RestMethod @params -Body '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"ldl_get","arguments":{"file":"round.ldl.ton","kind":"case","id":"tie"}}}'
            if ($reply.result.isError) { throw "$mode scope lookup failed. $($reply.result.content[0].text)" }
            $page = $reply.result.content[0].text | ConvertFrom-Json
            if ($page.total -ne 1 -or $page.items[0].path -ne $file) { throw "Incorrect $mode scope." }
            if ($mode -eq 'files' -and $details.files.Count -ne 2) { throw 'Explicit membership changed.' }
            $null = Invoke-RestMethod -Method Post -Headers $headers -Uri $details.stopUrl -TimeoutSec 5
            if (!$server.WaitForExit(5000) -or (Test-Path -LiteralPath $details.tokenFile)) { throw 'Server did not shut down cleanly.' }
        } finally {
            foreach ($process in @($server, $launcher)) {
                if ($process) {
                    if (!$process.HasExited) { $process.Kill(); $process.WaitForExit() }
                    $process.Dispose()
                }
            }
        }
    }
    Write-Output 'Verified blocking and background MCP, connection details and shutdown.'
} finally {
    if (!$env:LDL_CLI) { Remove-Item -LiteralPath $exe }
}
