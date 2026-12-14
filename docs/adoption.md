# Verify a governed user edit

**LDL-7 · development build** · [Selection](selection.md) · [CLI](cli.md) · [Governance records](ton.md#governance-records)

The [review library](examples/adoption/reviews.ldl.ton) contains a reader,
a writer and an unrelated event handler. The [editor](examples/adoption/edit.ton)
selects `sales.reviews.editNote`. The [dashboard](examples/adoption/summary.ton)
selects `sales.reviews.summary`. Each consumer pins the same source and
[training host](examples/adoption/bindings.ton) and chooses its own policies.

## Try the example

Use the checkout root and a fresh output directory. Run the JavaScript
observer with Node.js 22 or later. The observer uses an in-memory store
and a fake audit service.

```powershell
$manifest = 'docs/examples/adoption/edit.ton'
ldl plan --adoption $manifest
ldl explain sales.reviews.editNote --adoption $manifest
ldl validate --adoption $manifest
ldl translate --adoption $manifest --out review
node scripts/observe-reviews.mjs review/resolved.json observed.json
ldl verify --adoption $manifest --out review --observations observed.json --locked --offline
```

The result is one operation, three mandatory policies and four cases.
Use `ldl resolve --adoption $manifest --out selected` for just the lock
and Resolved LDL. Use `translate` for a complete verification directory.
Run `ldl plan --adoption docs/examples/adoption/summary.ton` to compare.

| Selected operation | Calls and access | Evidence |
| --- | --- | --- |
| `summary` | Reads through `status` and `note`. Only `sales.ordersDb` is bound. | Status, null note, found and missing review |
| `editNote` | Reads the current revision, updates the note and appends to `sales.auditSystem`. | Successful save, stale revision, retry and audit outage |

The training policy rejects the edit when the audit service is unavailable.
A stale attempt leaves the record alone. Repeating the same successful request
returns the saved revision and produces one entry. The entry contains the
actor, timestamp, review ID, changed field names and before/after revisions.
The note contents are excluded. These are illustrative consumer choices.

## Determine which policies apply

The [consumer declarations](examples/adoption/edit.governance.ton) order
organization, application, library, domain, module and definition assignments.
The resolver combines explicit labels with operation actions, storage effects
and the optional pinned application's surface. Storage activates
`persistentStorage`. A database write activates `userEdits` conservatively.
A surface calling the selected operation activates `userInterfaces`.
`always` survives every filter. The host supplies the actual binding
revisions and permissions. Declaring a resource in a policy never grants it.

The audit record `example/audit@1.0.0#P3` has two origins and one body.
The [retention set](examples/adoption/retention.ldl.ton) applies to both
targets. Guidance stays advisory. Additional mandatory rules accumulate.
The plan reports incompatible requirements with their origins. Mark ambiguous
policy prose with `--review-question` and resolve it with the owner before
adoption. Unresolved questions and unknown mandatory applicability block
translation. The example libraries use synthetic approval status solely to
exercise the gate.

The resolver checks the selected module's local call graph, database objects,
tenant scope, field grants, resource revisions and denied provider effects.
It retains provider reads and inserts. Unselected operations, bindings and
handlers stay out of the result. An unsupported call across modules, event
import or unresolved requirement stops selection. The original
[function resolver](cli.md#bring-another-function) still handles pinned
pure functions across libraries.

## Review an exception

The consumer supplies a separate [exception review](ton.md#consumer-governance)
with `--exceptions FILE` on each command. For adoption, set `manifestSha256`
to the digest of the complete adoption manifest. Name the exact target,
qualified policy, reason and an approver listed in the manifest's `reviewers`.
Changing a source pin requires a fresh review. The resource checks remain
in force. The CLI checks the declared authority and file relationships.
The consumer must authenticate the reviewer through its own review process.

## Check the observations

The `ldl-adoption-lock-draft/1` lock records the source digests, selected
graph, governance origins, exceptions and cases. Its fingerprint covers
the deterministic plan with the fingerprint field empty. The
`ldl-domain-resolved-draft/1` output, implementation brief, scenarios and
`ldl-observations-draft/1` report carry that fingerprint.

`validate` checks declarations. `verify` and `check` also recompute the
generated files offline and require a separate observed outcome for every
selected case. The [runner](../scripts/observe-reviews.mjs) executes case
inputs without reading expected results. The verifier compares full JSON
values, including the audit entries. The observation file is outside the
generated directory. This comparison cannot authenticate the runner or
establish that untested paths behave the same way.

Try the faulty adapter. Verification must fail.

```powershell
node scripts/observe-reviews.mjs review/resolved.json broken.json --omit-audit
ldl verify --adoption $manifest --out review --observations broken.json --locked --offline
```

## Upgrade and roll back

Run [the complete rehearsal](../scripts/Test-Adoption.ps1) with a compiled
CLI. It compares the dashboard to the PowerShell pilot, omits the audit
call, upgrades the editor's policy, tests changed and missing evidence,
checks tampering, and selects the original release directory again.

```powershell
go build -o .build/ldl.exe .
./scripts/Test-Adoption.ps1 -Cli .build/ldl.exe
```

Keep a complete reviewed directory for each revision. Switch sources,
manifests, bindings, lock, translations and observation records together.
After rollback, repeat offline verification against the original directory.
