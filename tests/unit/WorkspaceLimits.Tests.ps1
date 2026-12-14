$ErrorActionPreference = 'Stop'
$check = "$PSScriptRoot/../../scripts/Test-WorkspaceLimits.ps1"
$path = [IO.Path]::GetTempFileName()
try {
    $limits = [ordered]@{
        lines = 50000
        edits = 500
        warmGet = @{ p95Ms = 25 }
        mcp = @{ p95Ms = 500 }
        peakServerBytes = 128MB
        largestReplyBytes = 4KB
    }
    $limits | ConvertTo-Json | Set-Content -LiteralPath $path
    & $check -Path $path
    foreach ($key in $limits.Keys) {
        $limit = if ($key -in 'warmGet', 'mcp') { $limits[$key].p95Ms } else { $limits[$key] }
        foreach ($value in @($null, 0, -1, 'invalid', ($limit + 1))) {
            $candidate = $limits | ConvertTo-Json | ConvertFrom-Json -AsHashtable
            if ($key -in 'warmGet', 'mcp') { $candidate[$key].p95Ms = $value }
            else { $candidate[$key] = $value }
            $candidate | ConvertTo-Json | Set-Content -LiteralPath $path
            try { & $check -Path $path }
            catch {
                if ($_.Exception.Message -notmatch 'Invalid or excessive|Release measurements require') { throw }
                continue
            }
            throw "Accepted invalid measurement for $key."
        }
    }
} finally {
    Remove-Item -LiteralPath $path
}
