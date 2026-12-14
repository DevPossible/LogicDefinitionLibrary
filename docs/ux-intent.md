# Describe the experience to a designer

**Draft · LDL-1 · F-007** · [Application profile](applications.md) · [Decision 0014](decisions/0014-ux-intent.md)

An LDL describes what people need to perceive, understand and accomplish.
The consuming agent designs and implements the experience for its platform.
Give it the brief you would give a UX designer.

Capture mandatory outcomes alongside the brief. For example, the
[confidentiality policy](examples/governance.ldl.ton) forbids showing
a plaintext password. Ask the owner which surfaces and reveal actions
it covers. Use a synthetic value and check input, failed submission and
recovery on every covered client. Keep secrets out of screenshots and
test logs. A [surface reference](applications.md) helps find affected
journeys. The consumer still needs to run them on the chosen platform.

## Start with a task

> Reviewers move quickly between reviews. They need to know the current
> decision at a glance and read the latest note in context. A review can
> have no note. If a connection fails, let them try the same review again.
> Never leave them reading a note from the previous review.

On a wide display the agent might keep the review list and detail together.
On a phone it might open a detail view and restore the reader's place on
return. Both designs can meet the brief. Neither layout is a requirement.

## Write a brief for each user-facing surface

The [dashboard example](examples/dashboard.application.ton) adds an optional
`uxIntent` to the `review` surface. The field names illustrate one possible
format. The surface identifies the entry point and interface. Its journeys
supply examples of what people should experience in each state.

| Designer's question | What to record |
| --- | --- |
| Who is here and why? | Name the actors, their context and the outcome they need. A role in a brief grants no permissions. |
| What matters first? | Identify the information, its source, relative importance and which facts belong together. Here `status` is primary and `note` supports it. |
| What can people do? | Give each action a stable ID. Specify when it is available, required inputs, validation, confirmation, destination and context to retain as applicable. |
| What changes after an action? | Link to journeys for progress, success, empty results, denial, failure and recovery. Refer to existing operations or interfaces for effects. |
| Who might be left out? | Describe accessibility outcomes. In this browser example every action must work by keyboard and assistive technology must receive state changes. |

For an editable experience, a brief might say “A manager can inspect line
items without losing a pending decision. Ask for confirmation before approval.
If the manager rejects the order, require a reason and keep it when validation
fails.” Link each decision to the corresponding workflow step. The workflow
owns the business rules. The brief explains how people encounter them.

## Follow one action through the contract

In the dashboard, `retry` is available in `unavailable`. Its `journey` points
to `offline`. The `onAction` example follows a retry through `waiting` to
`open` for the Q1 fixture. These are references to existing journeys. A
different response still follows the applicable journey, such as `denied`.

```gherkin
@draft @dashboard @offline
Scenario: Recover the current review after a connection failure
  Given another review's note was visible before I requested Q1
  And the request failed because the server was unreachable
  Then I can retry without seeing the previous note
  When I retry using the keyboard
  Then the client requests Q1 again and announces loading
  And the previous note stays hidden
  When the server returns Approved with a null note
  Then I can read Approved and No note for Q1
```

Run the same scenario through each client's public interface with a scripted
API. A test adapter can locate a native control by its accessible name and role.
The shared scenario identifies the action by purpose. Check the request ID and
announcements as well as the final text. A client that briefly reveals the old
note fails even if its final answer is right.

Review qualitative goals with people too. Can a reviewer tell what happened
without reading the note? Record that evidence separately from automated results.
The PowerShell check validates example references only. All seven dashboard
journeys remain unverified.

## From extraction to implementation

1. **Extract or author.** Ask why each element exists. A badge beside a note
   suggests status matters. Confirm the priority with the owner and keep the
   original controls, screenshots and inferred intent in private evidence until
   reviewed. Flag conflicts and unknowns.
2. **Publish.** Review the brief, constraints and linked journeys together.
   Keep widget types, coordinates, styling, platform gestures and framework
   choices in the consumer project. A reusable task such as finding a customer
   can share one brief across journeys that use the same surface.
3. **Select.** In the proposed Resolved LDL, include the selected surface's
   intent, applicable journeys and interface contract on its target. Resolve
   server operations separately. Selecting only `sales.reviews.summary` brings
   in no dashboard or UX requirements.
4. **Design and verify.** Give the agent the target brief and cases alongside
   the local design system, UX skills and existing application conventions.
   Let it choose controls, layout and navigation. Test observable outcomes and
   review usability before claiming parity. Escalate unmet requirements.
