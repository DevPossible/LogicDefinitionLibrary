# Exercise the same draft through the PowerShell reader and the CLI report.
$ErrorActionPreference = 'Stop'
$root = Join-Path $PSScriptRoot '../..'
$path = Join-Path $root 'docs/examples/governance.ldl.ton'
$before = (Get-FileHash -LiteralPath $path -Algorithm SHA256).Hash.ToLowerInvariant()
$library = & "$root/docs/examples/Read-Ldl.ps1" $path | ConvertFrom-Json
foreach ($entry in @(
    @{ Scope = 'userInterfaces'; Policy = 'P001' }
    @{ Scope = 'persistentStorage'; Policy = 'P002' }
    @{ Scope = 'userEdits'; Policy = 'P003' }
)) {
    $arguments = @('explain', 'sales', '--governance', $path, '--scope', $entry.Scope)
    if ($env:LDL_CLI) {
        $raw = & $env:LDL_CLI @arguments
    } else {
        $raw = & go -C $root run . @arguments
    }
    if ($LASTEXITCODE -ne 0) { throw "Could not explain $($entry.Scope)." }
    $report = $raw | ConvertFrom-Json
    $policy = $entry.Policy
    if ($report.id -cne $library.id -or $report.status -cne 'Draft' -or
        $report.sha256 -cne $before -or $report.scope -cne $entry.Scope -or
        ($report.policies.PSObject.Properties.Name -join ',') -cne $policy -or
        $report.policies.$policy.requirement -cne $library.policies.$policy.requirement) {
        throw "Incorrect policy or provenance for $($entry.Scope)."
    }
    if ($policy -ceq 'P003' -and (($report.policies.P003.requires -join ',') -cne 'auditSystem' -or
        $report.guidance.G1.recommendation -cne $library.guidance.G1.recommendation)) {
        throw 'Expected separate audit obligation and concurrency recommendation.'
    }
}
if ((Get-FileHash -LiteralPath $path -Algorithm SHA256).Hash.ToLowerInvariant() -cne $before) {
    throw 'The governance source changed during inspection.'
}
Write-Output 'Verified governance selection and source identity for three scopes.'
