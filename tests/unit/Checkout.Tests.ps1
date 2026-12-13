# Check the checkout fixture against existing discount cases and scripted resource replies.
# This is an independent example check, not an LDL interpreter.
$ErrorActionPreference = 'Stop'
$root = Join-Path $PSScriptRoot '../../docs/examples'
$checkout = & "$PSScriptRoot/../../docs/examples/Read-Ldl.ps1" "$root/checkout.ldl.ton" | ConvertFrom-Json
$discount = & "$PSScriptRoot/../../docs/examples/Read-Ldl.ps1" "$root/discount.ldl.ton" | ConvertFrom-Json
$units = $checkout.domain.definitions
$pin = $checkout.dependencies[0]
if ($pin.id -cne $discount.id -or $pin.version -cne $discount.version -or $pin.as -cne 'offers') {
    throw 'Checkout must pin the example discount as offers.'
}
if ($checkout.domain.name -cne 'checkout' -or $checkout.domain.operation -or $checkout.domain.calls) {
    throw 'Checkout is a namespace only.'
}
$expected = @{
    price   = @('process', 'offers.discount')
    quote   = @('process', 'price')
    savings = @('function', 'quote')
}
foreach ($resource in 'identity', 'catalog') {
    if ($units.$resource.kind -cne 'resource' -or $units.$resource.phase -cne 'runtime') {
        throw "Expected runtime resource $resource"
    }
}
$direct = $units.quote.access | ForEach-Object { "$($_.resource).$($_.operation)" }
if (($direct -join ',') -cne 'identity.canQuote,catalog.getPrice') { throw 'Unexpected quote access.' }
foreach ($name in $expected.Keys) {
    $unit = $units.$name
    $signature = @($unit.kind) + @($unit.calls)
    if (Compare-Object $expected[$name] $signature -CaseSensitive -SyncWindow 0) {
        throw "Unexpected definition or calls for $name"
    }
    foreach ($rule in $unit.rules.PSObject.Properties.Name) {
        if ($rule -cnotin $unit.cases.rule) { throw "Uncovered rule $name/$rule" }
    }
    foreach ($case in $unit.cases) {
        $label = "$name/$($case.id)"
        if (!$unit.rules.($case.rule)) { throw "Missing rule in $label" }
        $failure = $null
        if ($name -eq 'price') {
            if ($case.trace) { throw "Unexpected resource in $label" }
            $cents, $percent = $case.args
        } else {
            $subject, $sku, $percent = $case.args
            $identity = $case.trace[0]
            if ($identity[0] -cne 'identity.canQuote' -or $identity[1] -cne $subject) {
                throw "Expected identity check first in $label"
            }
            if ($identity[2] -is [bool] -and $identity[2]) {
                if ($case.trace.Count -ne 2 -or $case.trace[1][0] -cne 'catalog.getPrice' -or
                    $case.trace[1][1] -cne $sku) { throw "Expected one catalog read in $label" }
                $cents = $case.trace[1][2]
                if ($cents -is [string] -and $cents -ceq 'UNAVAILABLE') { $failure = 'UNAVAILABLE' }
            } else {
                if ($case.trace.Count -ne 1) { throw "Unexpected call after identity failure in $label" }
                if ($identity[2] -is [bool]) { $failure = 'DENIED' }
                elseif ($identity[2] -ceq 'UNAVAILABLE') { $failure = 'UNAVAILABLE' }
                else { throw "Invalid identity reply in $label" }
            }
        }
        if (!$failure) {
            $match = @($discount.cases | Where-Object { $_.args[0] -eq $cents -and $_.args[1] -eq $percent })
            if ($match.Count -ne 1) { throw "Missing unique discount vector for $label" }
            $failure = $match[0].error
        }
        if ($failure) {
            if ($case.error -cne $failure -or $case.PSObject.Properties['result']) { throw "Wrong error in $label" }
        } else {
            $saved = $match[0].result
            if ($case.PSObject.Properties['error']) { throw "Unexpected error in $label" }
            if ($name -eq 'savings') {
                if ($case.result -ne $saved) { throw "Wrong savings in $label" }
            } elseif ($case.result.saved -ne $saved -or $case.result.due -ne ($cents - $saved)) {
                throw "Wrong price in $label"
            }
        }
    }
    Write-Output "checkout.$name verified $($unit.cases.Count) examples."
}
