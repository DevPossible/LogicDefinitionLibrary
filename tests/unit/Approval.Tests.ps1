# Replay each example one step at a time, retaining only serialized state between calls.
$ErrorActionPreference = 'Stop'
$units = (& "$PSScriptRoot/../../docs/examples/Read-Ldl.ps1" "$PSScriptRoot/../../docs/examples/checkout.ldl.ton" | ConvertFrom-Json).domain.definitions
$workflow = $units.approval
if ($units.quote.kind -cne 'process' -or $units.quote.completion -cne 'final' -or
    $workflow.kind -cne 'workflow' -or $workflow.initial -cne 'Draft' -or
    $workflow.terminal -cnotcontains 'Approved') { throw 'Unexpected checkout execution contract.' }

$wrapper = $units.submitForReview
if ($wrapper.kind -cne 'function' -or ($wrapper.calls -join ',') -cne 'approval.submit') {
    throw 'Expected submitForReview to invoke only approval.submit.'
}
$example = $wrapper.cases[0]
$id, $revision, $subject, $sku, $percent = $example.args
$quoteCase = @($units.quote.cases | Where-Object {
    $_.id -ceq $example.quoteCase -and ($_.args -join ',') -ceq "$subject,$sku,$percent"
})
if ($quoteCase.Count -ne 1 -or $example.result.instanceId -cne $id) { throw 'Invalid submit example.' }
$submission = [pscustomobject]@{
    name = 'submit'
    expectedRevision = $revision
    quoteCase = $quoteCase[0].id
    state = $example.result.state
    revision = $example.result.revision
    submittedQuote = $example.result.submittedQuote
}
$sequences = @($workflow.cases) + [pscustomobject]@{ instanceId = $id; steps = @($submission) }
$count = 0
foreach ($sequence in $sequences) {
    $commands = @{}
    $saved = @{ instanceId = $sequence.instanceId; revision = 0; state = $workflow.initial; submittedQuote = $null } |
        ConvertTo-Json -Compress
    foreach ($step in $sequence.steps) {
        $snapshot = $saved | ConvertFrom-Json
        $label = "$($sequence.instanceId)/$($step.name) at revision $($snapshot.revision)"
        $transition = @($workflow.steps | Where-Object {
            $_.from -ceq $snapshot.state -and $_.name -ceq $step.name
        })
        $failure = $null
        $events = @()
        $request = @($step.name, $step.expectedRevision, $step.quoteCase) | ConvertTo-Json -Compress
        $previous = if ($step.commandId) { $commands[$step.commandId] }
        if ($previous) {
            if ($previous.request -cne $request) { $failure = 'COMMAND_CONFLICT' }
            else { $snapshot = $previous.outcome | ConvertFrom-Json }
        }
        elseif ($step.expectedRevision -ne $snapshot.revision) { $failure = 'STALE' }
        elseif (!$transition.Count) { $failure = 'INVALID_STEP' }
        elseif ($transition.Count -ne 1 -or $snapshot.state -cin $workflow.terminal) {
            throw "Invalid transition table for $label"
        } elseif ($step.name -ceq 'submit') {
            if (($transition[0].calls -join ',') -cne 'quote') { throw "Expected quote for $label" }
            $reply = @($units.quote.cases | Where-Object id -CEQ $step.quoteCase)
            if ($reply.Count -ne 1) { throw "Missing quote fixture for $label" }
            $failure = $reply[0].error
            if (!$failure) { $snapshot.submittedQuote = $reply[0].result }
        } else {
            if ($transition[0].calls.Count -or $step.quoteCase) { throw "Unexpected repricing for $label" }
            if ($step.name -ceq 'requestChanges') { $snapshot.submittedQuote = $null }
        }
        if (!$failure -and !$previous) {
            $snapshot.state = $transition[0].to
            $snapshot.revision++
            $saved = $snapshot | ConvertTo-Json -Compress
            $events = $transition[0].emits
            if ($step.commandId) { $commands[$step.commandId] = @{ request = $request; outcome = $saved } }
        }
        if (($events -join ',') -cne ($step.emitted -join ',')) { throw "Unexpected events for $label" }
        if ($failure -cne $step.error -or $snapshot.state -cne $step.state -or
            $snapshot.revision -ne $step.revision -or $snapshot.instanceId -cne $sequence.instanceId -or
            $snapshot.submittedQuote.saved -ne $step.submittedQuote.saved -or
            $snapshot.submittedQuote.due -ne $step.submittedQuote.due) {
            throw "Unexpected step outcome for $label"
        }
        $count++
    }
}
Write-Output "checkout.approval verified $count step outcomes across $($sequences.Count) instances."
