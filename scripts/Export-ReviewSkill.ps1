#Requires -Version 7.0
# The sample publisher bundles an offline snapshot. It never fetches a tool or contacts a service.
[CmdletBinding()]
param()
$ErrorActionPreference = 'Stop'
$root = Split-Path $PSScriptRoot -Parent
$examples = Join-Path $root 'docs/examples'
$folder = Join-Path $root '.build/ton-skills/ldl-sales-reviews'
$bundle = New-Item -ItemType Directory -Path "$folder/bundle" -Force
$library = & "$examples/Read-Ldl.ps1" "$examples/reviews.ldl.ton" | ConvertFrom-Json
$catalog = foreach ($member in $library.domain.definitions.reviews.definitions.PSObject.Properties) {
    "- sales.reviews.$($member.Name) - $($member.Value.operation)"
}
$files = 'reviews.ldl.ton', 'checkout.ldl.ton', 'consumer.ton', 'Read-Ldl.ps1', 'Get-ReviewPlan.ps1', 'Convert-ReviewLibrary.ps1'
$hashes = foreach ($file in $files) {
    Copy-Item -LiteralPath "$examples/$file" -Destination $bundle.FullName -Force
    $hash = (Get-FileHash -LiteralPath "$bundle/$file").Hash.ToLowerInvariant()
    "- $file sha256:$hash"
}
$template = Get-Content "$PSScriptRoot/reviews.skill.in" -Raw
$text = $template.Replace('{version}', $library.version).Replace('{members}', ($catalog -join "`n")).Replace('{hashes}', ($hashes -join "`n"))
Set-Content -LiteralPath "$folder/SKILL.md" -Value $text -Encoding utf8NoBOM -NoNewline
Write-Output "Built the offline review skill in $folder."
