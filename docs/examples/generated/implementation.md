# Review implementation and test brief

Generated from example/reviews@1.0.0 sha256:da99e06db187da43f600cc016165c4e19e9f4d83c7ce3cbdf8b44ef575814cde. Regenerate from the consumer manifest after changes.

Target **review-dashboard**. Expose only **sales.reviews.summary**.
Implement the selected rules in the host language. Keep test adapters separate.
Run reviews.feature against the public entry and test-only bindings for dependencies.
Check each case ID exactly once. Fail unexpected calls and preserve nulls and error codes.

## sales.reviews.status

~~~text
status(id) -> string | NOT_FOUND
~~~
- S1 Read this tenant's status by ID. Return NOT_FOUND for no match.
- Direct access {"action":"select","columns":["tenantId","id","status"],"resource":"db","schema":"sales","scope":"currentTenant","view":"ReviewStatus"}
- Test sales.reviews.status.approved against rule S1.

## sales.reviews.note

~~~text
note(id) -> string? | NOT_FOUND
~~~
- N1 Return the note for this tenant and ID. Return NOT_FOUND for no match.
- Direct access {"action":"select","columns":["tenantId","id","note"],"resource":"db","schema":"sales","scope":"currentTenant","table":"Review"}
- Test sales.reviews.note.empty against rule N1.

## sales.reviews.summary

~~~text
summary(id) -> {status, note} | NOT_FOUND
~~~
Calls status, note.
- R1 Combine the status and note for one ID. Stop on the first missing row.
- Test sales.reviews.summary.found against rule R1.
- Test sales.reviews.summary.missing against rule R1.

## Effective resource access

Use only approved bindings and scoped operations. Use resource doubles in tests.
~~~json
[
  {
    "path": "summary -> status",
    "resource": "sales.ordersDb",
    "use": {
      "action": "select",
      "columns": [
        "tenantId",
        "id",
        "status"
      ],
      "resource": "db",
      "schema": "sales",
      "scope": "currentTenant",
      "view": "ReviewStatus"
    },
    "effects": [
      "database.read"
    ],
    "providerReads": [
      "sales.Decision.tenantId",
      "sales.Decision.id",
      "sales.Decision.status"
    ],
    "providerInserts": null
  },
  {
    "path": "summary -> note",
    "resource": "sales.ordersDb",
    "use": {
      "action": "select",
      "columns": [
        "tenantId",
        "id",
        "note"
      ],
      "resource": "db",
      "schema": "sales",
      "scope": "currentTenant",
      "table": "Review"
    },
    "effects": [
      "database.read"
    ],
    "providerReads": null,
    "providerInserts": null
  }
]
~~~
