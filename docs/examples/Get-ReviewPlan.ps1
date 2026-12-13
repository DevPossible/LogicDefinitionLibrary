#Requires -Version 7.0
# Offline example for sales.reviews and its imported checkout event. No generation or live I/O.
[CmdletBinding()]
param(
    [object]$Consumer = (& "$PSScriptRoot/Read-Ldl.ps1" "$PSScriptRoot/consumer.ton" | ConvertFrom-Json),
    [object]$Library = (& "$PSScriptRoot/Read-Ldl.ps1" "$PSScriptRoot/reviews.ldl.ton" | ConvertFrom-Json)
)
$ErrorActionPreference = 'Stop'
$domain = $Library.domain.definitions
$module = $domain.reviews
$members = $module.definitions
$prefix = 'sales.reviews.'
$ordered = [Collections.Generic.List[string]]::new()
$edges = [Collections.Generic.List[string]]::new()
$bindings = [Collections.Generic.List[string]]::new()
$access = [Collections.Generic.List[object]]::new()
$contracts = [Collections.Generic.List[string]]::new()

function Resolve-ReviewBinding([string]$Alias) {
    if ($Alias -cnotin $module.resources.PSObject.Properties.Name) { throw "Unknown alias $Alias" }
    $name = $module.resources.$Alias
    $key = "sales.$name"
    $resource = $domain.$name
    $binding = $Consumer.bindings.$key
    if ($name -cnotin $domain.PSObject.Properties.Name -or $resource.type -cne 'database' -or
        $key -cnotin $Consumer.bindings.PSObject.Properties.Name -or $binding.revision -ne $resource.revision) {
        throw "Missing or incompatible binding $key"
    }
    if (!$bindings.Contains($key)) { $bindings.Add($key) }
    return @{ key = $key; schemas = $resource.schemas; allow = $binding.allow; deny = $binding.denyEffects }
}

function Add-ReviewAccess($Use, [string]$Path) {
    $db = Resolve-ReviewBinding $Use.resource
    $kinds = @('table', 'view', 'procedure' | Where-Object { $Use.$_ })
    if ($kinds.Count -ne 1 -or $Use.schema -cnotin $db.schemas.PSObject.Properties.Name) {
        throw "Unknown database object at $Path"
    }
    $kind = $kinds[0]
    $name = $Use.$kind
    $objects = $db.schemas.($Use.schema).("${kind}s")
    $label = "$Path -> $($db.key).$($Use.schema).$name $($Use.action)"
    if ($name -cnotin $objects.PSObject.Properties.Name -or $Use.scope -cne 'currentTenant') {
        throw "Unknown object or scope at $label"
    }
    $allowed = @($db.allow | Where-Object {
        $_.schema -ceq $Use.schema -and $_.$kind -ceq $name -and
        $_.action -ceq $Use.action -and $_.scope -ceq $Use.scope
    })
    if ($allowed.Count -ne 1) { throw "Missing or ambiguous policy at $label" }
    if ($kind -ceq 'procedure') {
        if ($Use.action -cne 'execute') { throw "Expected execute at $label" }
        $groups = 'inputs', 'outputs'
    } else {
        if ($Use.action -cne 'select' -and !($kind -ceq 'table' -and $Use.action -ceq 'update')) {
            throw "Unsupported action at $label"
        }
        $groups = 'columns'
    }
    foreach ($group in $groups) {
        $fields = $objects.$name.$group.PSObject.Properties.Name
        if (!$Use.$group.Count) { throw "Missing $group at $label" }
        foreach ($field in $Use.$group) {
            if ($field -cnotin $fields -or $field -cnotin $allowed[0].$group) {
                throw "Unknown or denied $group member $field at $label"
            }
        }
        if ($group -ceq 'inputs' -and ($fields | Where-Object { $_ -cnotin $Use.inputs })) {
            throw "Incomplete procedure inputs at $label"
        }
    }
    $provider = $objects.$name
    $effects = if ($kind -ceq 'procedure') { $provider.effects }
        elseif ($Use.action -ceq 'select') { 'database.read' }
        else { 'database.write' }
    if (!$effects) { throw "Unknown provider effects at $label" }
    foreach ($effect in $effects) {
        if ($effect -cin $db.deny) { throw "Denied effect $effect at $label" }
    }
    $access.Add([pscustomobject]@{
        path = $Path
        resource = $db.key
        use = $Use
        effects = @($effects)
        providerReads = $provider.providerReads
        providerInserts = $provider.providerInserts
    })
}

function Add-CheckoutContract([string]$Name, [string[]]$Ancestors, $Types) {
    if ($Name -cin 'integer','string','boolean') { return }
    if ($Name -cin $Ancestors) { throw "Cyclic contract $Name" }
    if ($contracts.Contains("checkout.$Name")) { return }
    $contract = $Types.$Name
    if ($Name -cnotin $Types.PSObject.Properties.Name -or $contract.kind -cnotin 'type','event') {
        throw "Unknown checkout contract $Name"
    }
    if ($contract.kind -ceq 'event') {
        Add-CheckoutContract -Name $contract.payload -Ancestors ($Ancestors + $Name) -Types $Types
    } elseif ($contract.base -ceq 'record') {
        foreach ($field in $contract.fields.PSObject.Properties) {
            Add-CheckoutContract -Name $field.Value -Ancestors ($Ancestors + $Name) -Types $Types
        }
    }
    $contracts.Add("checkout.$Name")
}

function Add-ReviewMember([string]$Name, [string[]]$Ancestors) {
    $path = ($Ancestors + $Name) -join ' -> '
    if ($Name -cin $Ancestors) { throw "Cyclic calls at $path" }
    if ($Name -cnotin $members.PSObject.Properties.Name) { throw "Unknown member at $path" }
    if ($ordered.Contains("$prefix$Name")) { return }
    $unit = $members.$Name
    if ($unit.kind -cnotin 'function','process' -or $unit.access -isnot [array]) {
        throw "Expected callable with explicit access at $path"
    }
    foreach ($child in $unit.calls) {
        $edges.Add("$Name -> $child")
        Add-ReviewMember $child ($Ancestors + $Name)
    }
    foreach ($use in $unit.access) { Add-ReviewAccess $use $path }
    foreach ($eventName in $unit.consumes) {
        $import = & "$PSScriptRoot/Read-Ldl.ps1" "$PSScriptRoot/checkout.ldl.ton" | ConvertFrom-Json
        $pin = $Library.dependencies[0]
        if ($pin.id -cne $import.id -or $pin.version -cne $import.version -or
            $pin.as -cne 'checkout' -or $eventName -cne 'checkout.QuoteApproved') {
            throw "Unresolved event at $path"
        }
        Add-CheckoutContract -Name 'QuoteApproved' -Ancestors @() -Types $import.domain.definitions
    }
    $ordered.Add("$prefix$Name")
}

if (!$Consumer.roots.Count) { throw 'Select at least one entry.' }
foreach ($alias in $module.requires) { $null = Resolve-ReviewBinding $alias }
foreach ($entry in ($Consumer.roots | Sort-Object -CaseSensitive -Unique)) {
    if (!$entry.StartsWith($prefix, [StringComparison]::Ordinal)) { throw "Unknown entry $entry" }
    Add-ReviewMember $entry.Substring($prefix.Length) @()
}
[pscustomobject]@{
    target = $Consumer.target
    roots = $Consumer.roots
    generate = $ordered.ToArray()
    contracts = $contracts.ToArray()
    bindings = $bindings.ToArray()
    calls = $edges.ToArray()
    access = $access.ToArray()
}
