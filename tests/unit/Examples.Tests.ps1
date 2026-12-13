# Cross-check the draft vectors independently using exact decimal division.
$ErrorActionPreference = 'Stop'
$examples = Join-Path $PSScriptRoot '../../docs/examples'
$round = & "$PSScriptRoot/../../docs/examples/Read-Ldl.ps1" "$examples/round.ldl.ton" | ConvertFrom-Json
$discount = & "$PSScriptRoot/../../docs/examples/Read-Ldl.ps1" "$examples/discount.ldl.ton" | ConvertFrom-Json
$pin = $discount.dependencies[0]
if ($pin.id -cne $round.id -or $pin.version -cne $round.version) { throw 'Rounding pin mismatch.' }

foreach ($package in $round, $discount) {
    $seen = @{}
    foreach ($case in $package.cases) {
        $label = "$($package.id)/$($case.id)"
        if (!$case.id -or $seen.ContainsKey($case.id)) { throw "Missing or duplicate case ID in $label" }
        $seen[$case.id] = $true
        if (!$package.rules.($case.rule) -or $case.args.Count -ne 2) { throw "Invalid rule or arguments in $label" }
        $a, $b = $case.args
        $integers = ($a -is [long]) -and ($b -is [long])
        if ($package.id -ceq 'example/round') {
            $valid = $integers -and $a -ge 0 -and $a -le 100000000 -and $b -ge 1 -and $b -le 10000
            if ($valid) { $value = [decimal]$a / $b }
        } else {
            $valid = $integers -and $a -ge 0 -and $a -le 1000000 -and $b -ge 0 -and $b -le 100
            if ($valid) { $value = [decimal]$a * $b / 100 }
        }
        if ($valid) {
            $expected = [decimal]::Round($value, 0, [MidpointRounding]::AwayFromZero)
            if ($case.result -isnot [long] -or $expected -ne $case.result -or $case.PSObject.Properties['error']) {
                throw "Incorrect result in $label"
            }
        } elseif ($case.error -cne 'RANGE' -or $case.PSObject.Properties['result']) {
            throw "Expected RANGE in $label"
        }
    }
    foreach ($rule in $package.rules.PSObject.Properties.Name) {
        if ($rule -cnotin $package.cases.rule) { throw "Uncovered rule $rule" }
    }
    Write-Output "$($package.id) verified $($seen.Count) examples."
}
