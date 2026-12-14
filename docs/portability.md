# One discount rule in two runtimes

The [discount example](examples/discount.consumer.ton) asks for the amount
saved in cents. At 50% off a one-cent item, version 1 saves one cent. A
candidate version 2 rounds ties to even and saves zero. Both save two cents
on a three-cent item at 50%. That second example catches a tempting shortcut
of rounding every tie down.

## Reproduce the experiment

From the source checkout with Go, PowerShell 7.4+, the .NET 8 SDK and Node.js,
run the following in PowerShell. On Linux or macOS omit the `.exe` suffix.

```powershell
go build -o .build/ldl.exe .
./scripts/Test-Portability.ps1 -Cli .build/ldl.exe
```

The [runner](../scripts/Test-Portability.ps1) works under `.build`. Each clean
build uses a fresh copy of the consumer sources, a local-only NuGet source
and Node built-ins. It runs `ldl translate` and `ldl verify --locked --offline`
before the native tests. No model or remote package source is needed to
repeat the experiment once the tools are installed. CI provisions tools first.

The [C# consumer](../experiments/portability/Program.cs) uses decimal division
and the runtime's rounding modes. The [JavaScript consumer](../experiments/portability/consumer.mjs)
compares twice the remainder with the divisor. Each reads the cases from
`resolved.json`, checks additional inputs and hashes the ordered list of
savings. Neither consumer calls the other or uses the CLI to calculate savings.

## Observed results

| Check | Result |
| --- | --- |
| Published version 1 | Both passed all 5 rounding and 10 discount cases. Both rejected the deliberately wrong tie policy on `example/round/tie`. |
| Sweep | For every 0–500 cents and 0–100%, all 50,601 results agreed per policy. Savings stayed between zero and the amount and never decreased as the percentage rose. |
| Clean rebuild | The three inputs and four generated files matched byte for byte across two fresh builds. |
| Tampering | A modified implementation brief and a modified pinned source each failed verification. Both edits survived. |
| Graph | A second root shared one rounding node. `ldl explain` showed both chains. Conflicting pins named both source paths and produced no output directory. |
| Candidate and rollback | Both passed 15 candidate cases after changing the tie rule and two expectations. Restoring the original inputs and snapshot reproduced the initial hashes and sweep. |
| Synthetic runtime metadata | Windows-only printing and Android-only mobile support yielded no common runtime. The runner printed both required paths before generation. Adding Windows support to the mobile dependency admitted Windows. |

The sweep hashes cover comma-separated base-ten integers, ordered by amount
then percentage, with no final newline.

- Version 1 and rollback — `23633b6d8acc1cc32bd50748970597a81c454c33600dbfa7dc6669b477a72c07`
- Local version 2 — `2fb1a3418808efd113133ee463b2fa56d068ffc377a47353c570b40d561983e7`

One agent wrote both implementations. This checks agreement on a bounded
example. It leaves independent team interpretation, review cost and savings
versus a hand port unmeasured. The runner simulates platform compatibility.
This comparison covers local pure functions. The version 2 fixtures live
in the scratch directory and the draft scenarios retain their review status.

The [governed adoption rehearsal](adoption.md) runs separately in the
same Linux job. It compares the dashboard plan with the PowerShell
pilot and runs a JavaScript adapter against the editor's cases. It
checks an omitted audit call, policy changes and restoration of the
original pins and evidence. The .NET pricing runner covers pricing only.
