# Exercise the small offline example with in-memory changes to the draft fixtures.
$ErrorActionPreference = 'Stop'
$examples = Join-Path $PSScriptRoot '../../docs/examples'
$planner = Join-Path $examples 'Get-ReviewPlan.ps1'
$consumer = & "$PSScriptRoot/../../docs/examples/Read-Ldl.ps1" "$examples/consumer.ton" | ConvertFrom-Json
$library = & "$PSScriptRoot/../../docs/examples/Read-Ldl.ps1" "$examples/reviews.ldl.ton" | ConvertFrom-Json
$module = $library.domain.definitions.reviews
$members = $module.definitions

function Assert-PlanFailure([string]$Message) {
    try { $null = & $planner -Consumer $consumer -Library $library }
    catch {
        if ($_.Exception.Message.Contains($Message)) { return }
        throw
    }
    throw "Expected rejection containing $Message"
}

$plan = & $planner
if (($plan.generate -join ',') -cne 'sales.reviews.status,sales.reviews.note,sales.reviews.summary' -or
    $plan.contracts.Count -or $plan.access.Count -ne 2 -or $plan.bindings.Count -ne 1 -or
    $plan.access[0].use.view -cne 'ReviewStatus' -or $plan.access[1].use.table -cne 'Review' -or
    ($plan.access[1].use.columns -join ',') -cne 'tenantId,id,note') { throw 'Incorrect dashboard selection.' }

$consumer.roots += 'sales.reviews.note'
if ((& $planner $consumer).generate.Count -ne 3) { throw 'Duplicate member generated.' }
$consumer.roots = @('sales.reviews.summary')
$members.note.calls = @('summary')
Assert-PlanFailure 'summary -> note -> summary'
$members.note.calls = @()
$members.note.access[0].columns += 'owner'
Assert-PlanFailure 'denied columns member owner'
$members.note.access[0].columns = @('*')
Assert-PlanFailure 'denied columns member *'
$members.note.access[0].schema = 'wrong'
Assert-PlanFailure 'Unknown database object'
$consumer.roots = @()
Assert-PlanFailure 'Select at least one'
$consumer.roots = @('sales.reviews.missing')
Assert-PlanFailure 'Unknown member'
$consumer.roots = @('sales.reviews.editNote')
Assert-PlanFailure 'revision'
$binding = $consumer.bindings.'sales.ordersDb'
$binding.allow = @($members.editNote.access)
Assert-PlanFailure 'Denied effect database.write'
$binding.denyEffects = @()
$edit = & $planner $consumer $library
if (($edit.access.use.action -join ',') -cne 'select,update' -or
    ($edit.access[1].use.columns -join ',') -cne 'note,revision') { throw 'Update scope changed.' }

$consumer.roots = @('sales.reviews.recordApproval')
Assert-PlanFailure 'RecordApproval execute'
$binding.allow = @($members.recordApproval.access)
$binding.denyEffects = @('database.write')
Assert-PlanFailure 'Denied effect database.write'
$binding.denyEffects = @()
$handler = & $planner $consumer $library
if ($handler.generate.Count -ne 1 -or $handler.access.Count -ne 1 -or
    $handler.access[0].use.action -cne 'execute' -or
    ($handler.contracts -join ',') -cne 'checkout.Money,checkout.QuoteTotals,checkout.ApprovalNotice,checkout.QuoteApproved') {
    throw 'Handler must import event data without its producer.'
}
$library.dependencies[0].version = '9.9.9'
Assert-PlanFailure 'Unresolved event'
$library.dependencies[0].version = '1.0.0'
$members.recordApproval.access[0].inputs = @('eventId')
Assert-PlanFailure 'Incomplete procedure inputs'
$library.dependencies[0].version = '9.9.9'
$consumer.roots = @('sales.reviews.label')
$consumer.bindings = $null
$local = & $planner $consumer $library
if ($local.bindings.Count -or $local.access.Count -or $local.generate.Count -ne 1) {
    throw 'Unused bindings or imports leaked into local calculation.'
}
$module.requires = @('db')
Assert-PlanFailure 'Missing or incompatible binding'
$module.requires = @('other')
Assert-PlanFailure 'Unknown alias'
$module.requires = @()
$members.label.access = $null
Assert-PlanFailure 'explicit access'
Write-Output 'Verified selective planning, resource scopes and event dependencies.'
