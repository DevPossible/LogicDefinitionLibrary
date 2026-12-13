#Requires -Version 7.0
# Translate the local reviews fixture. Return artifacts in memory or explicitly export/check them.
[CmdletBinding()]
param(
    [string]$Manifest = "$PSScriptRoot/consumer.ton",
    [string]$OutputDirectory,
    [switch]$Check
)
$ErrorActionPreference = 'Stop'
$consumer = & "$PSScriptRoot/Read-Ldl.ps1" $Manifest | ConvertFrom-Json
$source = "$PSScriptRoot/reviews.ldl.ton"
$library = & "$PSScriptRoot/Read-Ldl.ps1" $source | ConvertFrom-Json
$plan = & "$PSScriptRoot/Get-ReviewPlan.ps1" -Consumer $consumer -Library $library
$members = $library.domain.definitions.reviews.definitions
$origin = "$($library.id)@$($library.version) sha256:$((Get-FileHash $source).Hash.ToLowerInvariant())"
$brief = [Collections.Generic.List[string]]::new()
$feature = [Collections.Generic.List[string]]::new()
$brief.Add('# Review implementation and test brief')
$brief.Add('')
$brief.Add("Generated from $origin. Regenerate from the consumer manifest after changes.")
$brief.Add('')
$brief.Add("Target **$($plan.target)**. Expose only **$($plan.roots -join ', ')**.")
$brief.Add('Implement the selected rules in the host language. Keep test adapters separate.')
$brief.Add('Run reviews.feature against the public entry and test-only bindings for dependencies.')
$brief.Add('Check each case ID exactly once. Fail unexpected calls and preserve nulls and error codes.')
$feature.Add("# Generated from $origin. Change publisher cases and regenerate.")
$feature.Add('@ldl @example-reviews')
$feature.Add('Feature: Sales review operations for the selected application')
$caseIds = [Collections.Generic.HashSet[string]]::new()
if ($plan.contracts.Count) {
    $types = (& "$PSScriptRoot/Read-Ldl.ps1" "$PSScriptRoot/checkout.ldl.ton" | ConvertFrom-Json).domain.definitions
    $pin = $library.dependencies[0]
    $import = "$($pin.id)@$($pin.version) sha256:$((Get-FileHash "$PSScriptRoot/checkout.ldl.ton").Hash.ToLowerInvariant())"
    $feature.Insert(1, "# Imported contracts from $import")
    $brief.Add('')
    $brief.Add("## Contracts from $import")
    foreach ($contract in $plan.contracts) {
        $definition = $types.($contract.Split('.')[-1])
        $brief.Add("- $contract " + ($definition | ConvertTo-Json -Depth 12 -Compress))
    }
}
foreach ($id in $plan.generate) {
    $name = $id.Split('.')[-1]
    $member = $members.$name
    $brief.Add('')
    $brief.Add("## $id")
    $brief.Add('')
    $brief.Add('~~~text')
    $brief.Add($member.operation)
    $brief.Add('~~~')
    if ($member.calls.Count) { $brief.Add("Calls $($member.calls -join ', ').") }
    foreach ($rule in $member.rules.PSObject.Properties) { $brief.Add("- $($rule.Name) $($rule.Value)") }
    foreach ($use in $member.access) { $brief.Add('- Direct access ' + ($use | ConvertTo-Json -Compress)) }
    foreach ($case in $member.cases) {
        $key = "$id.$($case.id)"
        if (!$caseIds.Add($key) -or !$member.rules.($case.rule)) { throw "Invalid case $key" }
        $brief.Add("- Test $key against rule $($case.rule).")
        $feature.Add('')
        $feature.Add("  @$key @rule.$($case.rule)")
        if (!$case.scenario -or $case.scenario -match '[\r\n]') { throw "Invalid scenario title for $key" }
        $feature.Add("  Scenario: $($case.scenario)")
        $argsJson = ConvertTo-Json -InputObject $case.args -Compress
        $result = ConvertTo-Json -InputObject $case.result -Compress
        switch ($name) {
            'status' {
                $feature.Add("    Given review $($case.args[0]) has status $($case.row.status)")
            }
            'note' {
                if ($null -ne $case.row.note) { throw "Unsupported note fixture $key" }
                $feature.Add("    Given review $($case.args[0]) exists with a null note")
            }
            'summary' {
                if ($case.replies.Count -eq 1 -and $case.replies[0] -ceq 'NOT_FOUND') {
                    $feature.Add("    Given review $($case.args[0]) has no matching status")
                } elseif ($case.replies.Count -eq 2 -and $null -eq $case.replies[1]) {
                    $feature.Add("    Given review $($case.args[0]) has status $($case.replies[0]) and a null note")
                } else { throw "Unsupported summary fixture $key" }
            }
            'editNote' { $feature.Add("    Given the revision check matches $($case.matchedRows) rows") }
            'label' { $feature.Add('    Given no external resources are available') }
            'recordApproval' {
                if ($case.after) {
                    $prior = @($member.cases | Where-Object id -CEQ $case.after)
                    if ($prior.Count -ne 1) { throw "Missing setup case for $key" }
                    $feature.Add("    Given event $($prior[0].eventId) was recorded with " + ($prior[0].payload | ConvertTo-Json -Compress))
                } else { $feature.Add("    Given event $($case.eventId) has never been recorded") }
                $argsJson = "event $($case.eventId) with " + ($case.payload | ConvertTo-Json -Compress)
                if ($case.deliveries) {
                    $argsJson += " delivered $($case.deliveries) times"
                    $result = ConvertTo-Json -InputObject $case.results -Compress
                }
            }
            default { throw "No scenario mapping for $id" }
        }
        $feature.Add("    When I invoke $id with $argsJson")
        if ($case.error) { $feature.Add("    Then the error code is $($case.error)") }
        else { $feature.Add("    Then the result equals $result") }
        if ($name -eq 'summary' -and $case.replies.Count -eq 1) { $feature.Add('    And no note lookup occurs') }
    }
}
$brief.Add('')
$brief.Add('## Effective resource access')
$brief.Add('')
$brief.Add('Use only approved bindings and scoped operations. Use resource doubles in tests.')
$brief.Add('~~~json')
$brief.Add((ConvertTo-Json -InputObject $plan.access -Depth 12))
$brief.Add('~~~')
$outputs = [ordered]@{
    'implementation.md' = (($brief -join "`n") -replace "`r`n", "`n") + "`n"
    'reviews.feature' = ($feature -join "`n") + "`n"
}
if (!$OutputDirectory) {
    if ($Check) { throw 'Specify the generated directory to check.' }
    return $outputs
}
if (!$Check) { New-Item -ItemType Directory -Path $OutputDirectory -Force | Out-Null }
foreach ($file in $outputs.Keys) {
    $path = Join-Path $OutputDirectory $file
    if ($Check) {
        if (!(Test-Path -LiteralPath $path -PathType Leaf) -or
            (Get-Content -LiteralPath $path -Raw) -cne $outputs[$file]) { throw "Missing or changed LDL artifact $path" }
    } else {
        Set-Content -LiteralPath $path -Value $outputs[$file] -NoNewline -Encoding utf8NoBOM
    }
}
Write-Output "Verified translation inputs for $($caseIds.Count) cases in $OutputDirectory (check=$Check)."
