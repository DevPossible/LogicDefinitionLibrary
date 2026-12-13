# Check the illustrative designer brief against its surface, journeys and API.
$ErrorActionPreference = 'Stop'
$profile = & "$PSScriptRoot/../../docs/examples/Read-Ldl.ps1" "$PSScriptRoot/../../docs/examples/dashboard.application.ton" | ConvertFrom-Json
$surface = $profile.surfaces[0]
$brief = $surface.uxIntent
$api = $profile.interfaces.($surface.uses)
if ($api.from -cne $surface.target -or $api.to -cne 'server' -or $profile.targets.browser.roots.Count -ne 0) {
    throw 'The browser must request the summary through the server.'
}
$primary = @($brief.information | Where-Object importance -CEQ 'primary')
$supporting = @($brief.information | Where-Object importance -CEQ 'supporting')
if (!$brief.purpose -or $brief.actors -cnotcontains 'reviewer' -or
    $primary.Count -ne 1 -or $primary[0].field -cne 'status' -or
    $supporting.Count -ne 1 -or $supporting[0].field -cne 'note' -or
    $api.results.'200' -cne '{status, note}') {
    throw 'The reviewer needs the status and supporting note from the summary response.'
}
$journeys = @{}
foreach ($journey in $profile.journeys) {
    if ($journey.surface -cne $surface.id -or $surface.states -cnotcontains $journey.state) {
        throw "Unknown surface or state in $($journey.id)."
    }
    $journeys.Add($journey.id, $journey)
}
$actions = @{}
foreach ($action in $brief.actions) {
    $actions.Add($action.id, $action)
    if (!$action.intent -or !$journeys.ContainsKey($action.journey) -or $journeys[$action.journey].state -cne $action.state) {
        throw "Missing intent or mismatched journey for $($action.id)."
    }
}
$retry = $journeys.offline.onAction
if ($actions.signIn.journey -cne 'signedOut' -or $actions.retry.journey -cne 'offline' -or
    $retry.id -cne 'retry' -or $journeys[$retry.pending].state -cne 'loading' -or
    $journeys[$retry.onSuccess].state -cne 'found') {
    throw 'Check the sign-in and retry actions and the pending and successful retry outcomes.'
}
Write-Output 'Checked dashboard UX references only. No client journeys were executed.'
