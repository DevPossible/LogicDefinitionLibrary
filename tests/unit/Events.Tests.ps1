# Validate event payload shape and replay against an in-memory procedure double.
$ErrorActionPreference = 'Stop'
$examples = Join-Path $PSScriptRoot '../../docs/examples'
$checkout = (& "$PSScriptRoot/../../docs/examples/Read-Ldl.ps1" "$examples/checkout.ldl.ton" | ConvertFrom-Json).domain.definitions
$sales = (& "$PSScriptRoot/../../docs/examples/Read-Ldl.ps1" "$examples/reviews.ldl.ton" | ConvertFrom-Json).domain.definitions
$handler = $sales.reviews.definitions.recordApproval
if ($checkout.QuoteApproved.payload -cne 'ApprovalNotice' -or $checkout.QuoteApproved.version -ne 1 -or
    $checkout.ApprovalNotice.fields.quote -cne 'QuoteTotals' -or $checkout.Money.unit -cne 'cent') {
    throw 'Incompatible approval payload.'
}
$decisions = @{}
foreach ($case in $handler.cases) {
    $payload = $case.payload
    if (!$payload.instanceId -or $payload.revision -isnot [long]) { throw 'Invalid approval identity.' }
    foreach ($field in 'saved', 'due') {
        $value = $payload.quote.$field
        if ($value -isnot [long] -or $value -lt $checkout.Money.min -or $value -gt $checkout.Money.max) {
            throw "Invalid cents in $field"
        }
    }
    $arguments = [ordered]@{
        tenantId = 'demo'
        eventId = $case.eventId
        id = $payload.instanceId
        revision = $payload.revision
        saved = $payload.quote.saved
        due = $payload.quote.due
    }
    if (Compare-Object @($arguments.Keys) $handler.access[0].inputs -CaseSensitive) {
        throw 'Procedure binding lost a payload field.'
    }
    $request = $arguments | ConvertTo-Json -Compress
    $expected = if ($case.error) { $case.error } else { $case.results }
    foreach ($outcome in $expected) {
        $key = $arguments.eventId
        if (!$decisions.ContainsKey($key)) {
            $decisions[$key] = $request
            $actual = $true
        } elseif ($decisions[$key] -ceq $request) { $actual = $false }
        else { $actual = 'EVENT_CONFLICT' }
        if (!$actual.Equals($outcome)) { throw "Incorrect outcome for $($case.id)" }
    }
}
if ($decisions.Count -ne 1) { throw 'Expected one logical decision.' }
Write-Output 'Verified approval payload, duplicate delivery and conflicting replay.'
