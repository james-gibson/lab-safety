# Safety Data Sheet — le.ss scheduled spend (one Jev decision request per pass)

> **`le-ss-spend`** · no listener · one paid decision request per pass ·
> egress `POST https://opencode.ai/inference/go/systemone/v1/systemone` ·
> owner `github.com/james-gibson/le.ss`
>
> Executable scenarios: [features/le-ss-spend-surface.feature](features/le-ss-spend-surface.feature) ·
> Sheet rev 1 · declared by `monitor/cmd/taskd`

Isotope: `sW0l6T54cGrQpXInY8bFAKuRxh1IH9YeZrytnyB8KVM` — derived from the linked feature; changing a step changes the token.

## §1 Identification

| field | value |
| --- | --- |
| surface id | `le-ss-spend` (scheduled paid decision request) |
| owner repo | `github.com/james-gibson/le.ss` |
| component | `monitor/cmd/taskd` and `monitor/internal/jev`, Go |
| endpoint | **none inbound**; egress `POST https://opencode.ai/inference/go/systemone/v1/systemone` |
| schedule | one pass per LaunchAgent fire (1800 s); at most one decision request per pass; `-min-interval` 6 h before a new forecast is seeded |
| measured allowance | `0.0002112` USD for one request (2026-12-10; varies with state length) |
| monthly ceiling | ≈`0.026` USD at the defaults (4/day × 31 days × `0.0002112`) |
| keychain | `security find-generic-password -s jeb -a oai -w`; the value is held in memory only |
| recorded | `decision.allowance_usd` in `forecast.json`; the alarm basis says `this forecast spent … allowance` |
| stop | `launchctl bootout gui/$(id -u)/io.le.ss.taskd`; no decision request follows |

## §2 Hazard identification

There is no served caller. The hazard is **economic**: a recurring paid request,
not a caller-exposed operation. The request is charged to the same allowance the
forecast is measuring.

| class | present | why |
| --- | --- | --- |
| `R` read | **yes** | plan meters, local usage store, one keychain item |
| `W` write | **yes** | forecast, choice, alarm, queue under `~/.config/le.ss/` |
| `E` egress | **yes** | the decision POST (and the free usage GET) |
| `X` exec | **yes** | keychain and `opencode stats` |
| `C` compute | no | no local caller computation; the model computes remotely |
| `H` honeypot | no | no decoy or trust-marking tool |
| **economic** | **yes** | one paid decision request per pass; bounded below |

### The alternative: not monitoring

The operator can choose not to run the monitor. That removes the scheduled spend
entirely, and it also removes the only early warning this lab has.

| | monitor at defaults | do not monitor |
| --- | --- | --- |
| monthly allowance cost | ≈`0.026` USD | `0` USD |
| decision requests/day | ≤4 | 0 |
| what you learn | rolling/weekly/monthly trajectory, a typed P(hit), an alarm | nothing until a paid call is refused |
| failure mode | the forecast itself spends ≈0.065% of a $40 limit | the limit is discovered at the first refused call; work stops until reset |
| record | `forecast.json`, `choice.json`, `usage.limit` alarm | no forecast, no usage alarm for that cycle |
| operator action | none required; the alarm names an owner action | discover the block, then wait for the reset or raise the plan |

The monitor's spend is charged to the allowance it monitors. At the defaults it
is ≈0.065% of a $40 monthly limit (the plan's shared allowance may differ); it is
not zero, and near the limit the monitor's own requests can be among the last.
The forecast and the alarm record the cost.

The sheet does **not** price the blocked work. The alarm states the expected loss
in blocked requests, not dollars; an unmeasured loss is `unknown`, never zero.

The `usage.limit` alarm's risk block is the counterfactual in miniature: unit
`requests`, low "1 blocked paid-model call if the limit is reached", high "all
paid-model calls until the monthly reset", confidence `estimated` or `unknown`.
Without the monitor, that block is never written. The loss is not smaller; it is
only unrecorded, and it is discovered at the first refused call instead of
before it.

The decision rule is therefore the operator's:

> Run the monitor when the expected cost of one unannounced block — work stopped
> until the reset, plus the attention to discover it — exceeds ≈`0.026` USD plus
> the review time. Do not run it when that cost is genuinely below the spend.

**Verdict:** a bounded, recorded, non-listening spend. The alternative is
legitimate and is declared here rather than left implicit.

## §3 Composition

One paid action and the reads that support it. There is no tool list, no caller,
and no fan-out.

| action | class | result |
| --- | --- | --- |
| `POST /inference/go/systemone/v1/systemone` | `E` | typed `noul` / `score` / `choice` answers plus `usage.opencode.allowance` |
| `GET /inference/go/v1/usage` | `E`/`R` | free read of the rolling, weekly, monthly meters |
| keychain read for the plan token | `X`/`R` | token in memory only |
| write `forecast.json` / `alarms.json` | `W` | allowance recorded; alarm updated |

The queue cannot add a request, a model, a URL, a header, or a second call. The
only inputs that choose the endpoint and model are operator flags.

## §4 First-aid measures

| failure | spend result | recovery |
| --- | --- | --- |
| keychain item missing or denied | no request, no spend | operator unlocks the item or sets `-keychain-service`/`-keychain-account` |
| decision endpoint `401`/`403` | no allowance recorded; task fails | operator checks the key's Go coverage |
| timeout or transport error | the request may have been charged; the response carries no allowance | treat the cost as `unknown`, not zero; the next plan meter shows it |
| model unavailable | no successful decision; no allowance recorded | operator confirms the model and plan tier |
| `-dry-run` | no decision request; no decision spend | the usage GET still runs; it is a read |
| lower `-min-interval` or a loop | more requests, more spend | restore the default; the interval is the control |
| agent stopped | no further requests | `launchctl bootout gui/$(id -u)/io.le.ss.taskd` |

A failed request is not retried. The task moves to `failed/` with a capped error.

## §5 Fire-fighting measures

- Stop the schedule: `launchctl bootout gui/$(id -u)/io.le.ss.taskd`.
- Stop one pass: terminate the foreground `le-ss-taskd`; the HTTP client and the
  child commands are cancelled by `exec.CommandContext`.
- No listener is opened, so there is no port to close and no caller to drain.
- The last `forecast.json`, `choice.json`, and `alarms.json` remain local and
  mode `0600`; they are not deleted by stopping the runner.
- A task in `running/` after a hard kill is left for the operator; a later pass
  does not run two copies because the claim is an atomic rename.

## §6 Accidental-release measures

- No caller can trigger the spend: there is no inbound socket, and a queue file
  cannot name a URL, model, header, method, or output path. The endpoint and
  model are operator flags.
- The token is read from the keychain child's stdout, held in memory, and sent
  only in the `Authorization: Bearer` header. It is never placed in argv, a log,
  a state file, or an error.
- A non-HTTPS base URL is refused unless the host is loopback.
- The request is one `POST`; there is no retry loop, fan-out, batch, or
  caller-controlled model.
- The queue and state directories are `0700`; the state files are `0600`.

## §7 Handling and storage

- The decision's allowance is stored in `forecast.json` as
  `decision.allowance_usd` and repeated in the `usage.limit` alarm basis.
- The forecast and choice are single latest records, replaced atomically; the
  queue's `done/` and `failed/` entries are pruned after seven days.
- No token, raw response, or caller-supplied content is stored. The evidence
  digest is a SHA-256 of the measured state and the typed answers.
- The alarm is a shared snapshot with `cmd/alarm-state`; this surface adds or
  replaces only `usage.limit`.
- **Rung status: not enforced (no rung claimed).** This is a scheduled local
  spend with no caller; the operator's schedule and keychain are the controls,
  not a 42i rung.

## §8 Exposure controls

| control | value |
| --- | --- |
| requests per pass | 1 `POST /systemone/v1/systemone` |
| cadence | ≤4/day at `-min-interval` 6 h and a 30-minute LaunchAgent |
| monthly ceiling | ≈`0.026` USD at the defaults |
| timeout | `-timeout` default 60 s; no retry after a failure |
| dry run | `-dry-run` reads the meters and prints the state; no decision request |
| stop | `launchctl bootout gui/$(id -u)/io.le.ss.taskd` |
| record | `decision.allowance_usd`; alarm basis |
| fan-out | none; no batch, loop, or caller-selected model |

## §9 Physical and chemical properties

One HTTPS `POST` with a JSON body (`model`, `state`, `questions`) and a JSON
response (`answers`, `usage`). The usage GET is a separate read. No inbound TCP,
no session, no streaming, no upload, no websocket.

## §10 Stability and reactivity

A failed request fails the task; it does not retry. A forecast younger than
`-min-interval` suppresses a new seed, so the 30-minute LaunchAgent does not
become a 30-minute bill. Near the limit, the monitor's own requests consume the
allowance it is measuring; the record makes that visible. Stopping the agent
stops the spend.

## §11 Toxicological information

Operator-scope risks: the monitor spends real allowance; do not lower
`-min-interval` or run the binary in a loop without accounting for it; do not
treat the forecast as authority to raise a plan or enable Extra Usage. The alarm
names an owner action and `action.auto` is always false. An unmeasurable loss is
`unknown`, never zero.

The alternative is a real choice: not monitoring spends nothing and learns
nothing until a paid call is refused. The sheet states the comparison; it does
not decide for the operator.

## §12 Ecological information

One outbound HTTPS `POST` per pass (the decision), plus the free usage `GET` and
one local `opencode stats` call. No telemetry, discovery, webhook, callback,
package install, or update check. No inbound network footprint.

## §13 Disposal considerations

`launchctl bootout gui/$(id -u)/io.le.ss.taskd`, then remove
`~/.local/bin/le-ss-taskd` and `~/Library/LaunchAgents/io.le.ss.taskd.plist` if
the runner is retired. The state files remain until the operator removes them;
they contain no token. Removing the agent stops the spend.

## §14 Transport information

Outbound HTTPS only. The client verifies the host certificate through the
standard Go HTTP client. No proxy, `Host` override, `X-Forwarded-*`, or
caller-supplied header is used. The base URL is a flag, not a queue field.

## §15 Regulatory information

This sheet is the le.ss pre-schedule declaration for `le-ss-spend`. It covers a
non-listening scheduled spend, not an MCP surface. Sheet rev 1. Canonical
Gherkin: `sheets/features/le-ss-spend-surface.feature`; validated with
`shell-to-gherkin/scripts/validate_spec.py`, canon token count **49**, parts
**8**; isotope `sW0l6T54cGrQpXInY8bFAKuRxh1IH9YeZrytnyB8KVM`. Validation reported
**clean**; run it twice for stable identity when editing.

Implementation checks in `monitor/cmd/taskd/main_test.go` cover one decision
request per pass, the minimum interval, `-dry-run` with no model call, the
allowance recorded in the forecast, the capped failure, and the `0600` state.
`monitor/internal/jev` covers the typed request and the response allowance.
Go tests and `go test -race` are the local verification; lab-safety Gherkin
validation is separate.

Enforcement status: **enforced** in code for one request per pass, the minimum
interval, no retry, `-dry-run` with no decision, the recorded allowance, and the
stop; **declared** for the operator's decision to monitor at all and the value of
blocked work. The alternative is declared, not priced.

## §16 Other information

Sheet revision 1. Surface source `le.ss/monitor/cmd/taskd`; decision client
`le.ss/monitor/internal/jev`; tests `le.ss/monitor/cmd/taskd/main_test.go` and
`monitor/internal/jev/jev_test.go`; launcher `le.ss/monitor/launchd/install.sh`.
The runner's read/write surface is declared in [`le-ss-taskd.md`](le-ss-taskd.md);
this sheet declares only the spend. The spend is declared before a LaunchAgent is
enabled, per le.ss's lab-safety contract.

**Declared vs actual:**

| claim | actual |
| --- | --- |
| one request per pass | one `POST /systemone/v1/systemone`; no fan-out |
| ≤4/day | 30-minute LaunchAgent plus `-min-interval` 6 h |
| ≈`0.026` USD/month | 4/day × 31 days × `0.0002112` |
| charged to the monitored allowance | `decision.allowance_usd` recorded; alarm basis states it |
| not monitoring is cheaper | true in dollars; no early warning; the first sign is a refused paid call; the loss is unrecorded, not absent |
| no retry | a failed request fails the task; no loop |
| stop | `launchctl bootout` stops the spend |
| proposal, not authority | the alarm names an owner action; `action.auto` false |

Findings at this revision: the monitor spends the allowance it monitors; at the
defaults the effect is ≈0.065% of a $40 limit, recorded in the forecast and the
alarm. The not-monitoring alternative is declared as a legitimate choice, with
its loss left `unknown` rather than given a fabricated dollar value.
