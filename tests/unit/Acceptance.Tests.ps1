# Exercise the illustrative list contract. No production code or native client runs here.
$ErrorActionPreference = 'Stop'
$source = & "$PSScriptRoot/../../docs/examples/Read-Ldl.ps1" "$PSScriptRoot/../../docs/examples/tasks.acceptance.ldl"

function Test-ListExample($document) {
    $known = @($document.rules.PSObject.Properties.Name) + @($document.behavioralConstraints.PSObject.Properties.Name)
    $covered = @()
    $validations = @{}
    foreach ($check in $document.validations) {
        if ($check.constraint -cnotin $document.behavioralConstraints.PSObject.Properties.Name -or
            $check.when -cne 'beforeMutation' -or !$check.failure.stop -or $check.failure.effects.Count) {
            throw "Invalid validation $($check.id)"
        }
        $known += $check.id
        $validations.Add($check.id, $check)
    }
    if ($validations.V1.constraint -cne 'C1' -or $validations.V1.failure.error -cne 'BLANK' -or
        $validations.V1.failure.retain -cne 'draft' -or $validations.V2.constraint -cne 'C2' -or
        $validations.V2.failure.error -cne 'MISSING') { throw 'Unexpected validation binding' }
    $case = $document.cases[0]
    $sequence = 'begin','blank','first','second','padded','complete','removeFirst','reopen','undo','removeOther','clear'
    if (($case.steps.id -join '/') -cne ($sequence -join '/')) { throw 'Incomplete journey or different step order' }
    $seen = @{}
    $order = @()
    $checked = @()
    $aliases = @{}
    $draft = $null
    foreach ($step in $case.steps) {
        if (!$step.id -or $seen.ContainsKey($step.id)) { throw "Duplicate or missing step ID" }
        $seen.Add($step.id, $step)
        foreach ($id in $step.checks) {
            if ($id -cnotin $known) { throw "Unknown requirement $id" }
            if ($validations[$id] -and $step.action -cnotin $validations[$id].actions) { throw "Wrong action for $id" }
            $covered += $id
        }
        $failure = $null
        if ($step.target -and $step.target -cnotin $order) { throw "Unknown fixture target $($step.target)" }
        switch -CaseSensitive ($step.action) {
            'start' { if ($seen.Count -ne 1) { throw 'Unexpected start' } }
            'add' {
                if ([string]::IsNullOrWhiteSpace($step.text)) {
                    $failure = $validations.V1.failure.error
                    $draft = $step.text
                    if ($step.expect.effects.Count -or !$step.expect.PSObject.Properties['effects']) { throw 'Expected no effects' }
                } else {
                    if (!$step.creates) { throw 'Missing fixture identity' }
                    $aliases.Add($step.creates, $step.text)
                    $order += $step.creates
                    $draft = $null
                }
            }
            'toggle' {
                if ($step.target -cin $checked) { $checked = @($checked -cne $step.target) }
                else { $checked += $step.target }
            }
            'remove' {
                $order = @($order -cne $step.target)
                $checked = @($checked -cne $step.target)
            }
            'restart' {
                if ($step.store -cne 'same') { throw 'Different store' }
                # Simulate a serialized snapshot only. A host restart needs separate evidence.
                $saved = @{order=$order; checked=$checked} | ConvertTo-Json | ConvertFrom-Json
                $order = $saved.order
                $checked = $saved.checked
                $draft = $null
            }
            default { throw "Unsupported action $($step.action)" }
        }
        $expected = $step.expect
        foreach ($field in 'order','checked','draft') {
            if (!$expected.PSObject.Properties[$field]) { throw "Missing observation $($step.id)/$field" }
        }
        if ($expected.error -cne $failure -or $expected.draft -cne $draft -or
            (ConvertTo-Json -Compress -InputObject $expected.order) -cne (ConvertTo-Json -Compress -InputObject $order) -or
            (ConvertTo-Json -Compress -InputObject $expected.checked) -cne (ConvertTo-Json -Compress -InputObject $checked)) {
            throw "Wrong observation at $($step.id)"
        }
    }
    if ($seen.reopen.action -cne 'restart' -or $aliases.a -cne 'Mail' -or $aliases.b -cne $aliases.a -or
        $aliases.c -cne '  Call  ') { throw 'Incomplete journey' }
    foreach ($id in $known) { if ($id -cnotin $covered) { throw "Uncovered requirement $id" } }
    $inventory = @{}
    foreach ($row in $document.evidence) {
        $inventory.Add($row.id, $row.source)
        if ($row.disposition -ceq 'mapped') {
            if ($row.case -cne $case.id -or !$seen.ContainsKey($row.step) -or !$row.checks) { throw "Missing trace $($row.id)" }
            foreach ($id in $row.checks) {
                if ($id -cnotin $seen[$row.step].checks) { throw "Broken trace $($row.id)" }
            }
        } elseif ($row.disposition -cnotin 'excluded','disputed','unresolved' -or !$row.reason) {
            throw "Missing disposition or reason $($row.id)"
        }
    }
    if (($inventory.Keys | Sort-Object) -join ',' -cne 'E1,E2,E3') { throw 'Incomplete evidence inventory' }
}

Test-ListExample ($source | ConvertFrom-Json)
$faults = @{
    'Invalid validation' = { param($d) $d.validations[0].constraint = 'unknown' }
    'Unexpected validation binding' = { param($d) $d.validations[0].failure.retain = 'nothing' }
    'Incomplete evidence' = { param($d) $d.evidence = $d.evidence[0..1] }
    'Wrong observation at complete' = { param($d) $d.cases[0].steps[5].expect.checked = @('a') }
    'Incomplete journey' = { param($d) $d.cases[0].steps = $d.cases[0].steps[0..6 + 8..10] }
    'Unknown fixture target' = { param($d) $d.cases[0].steps[8].target = 'a' }
    'Broken trace' = { param($d) $d.evidence[0].checks = @('R3') }
    'Missing disposition' = { param($d) $d.evidence[1].reason = '' }
    'Uncovered requirement' = { param($d) $d.rules | Add-Member NoteProperty R4 'Untested' }
}
foreach ($fault in $faults.GetEnumerator()) {
    $copy = $source | ConvertFrom-Json
    & $fault.Value $copy
    try { Test-ListExample $copy; throw "Accepted fault $($fault.Key)" }
    catch { if (!$_.Exception.Message.StartsWith($fault.Key)) { throw } }
}
Write-Output "Checked task assertions, evidence links and $($faults.Count) rejected mutations (snapshot only)."
