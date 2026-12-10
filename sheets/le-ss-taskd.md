# Safety Data Sheet — le.ss scheduled task runner (forecast.usage)

> **`le-ss-taskd`** · no listener · schedule-driven · one paid decision request per pass
> (declared in [`le-ss-spend.md`](le-ss-spend.md)) ·
> egress `GET https://opencode.ai/inference/go/v1/usage`
> and `POST https://opencode.ai/inference/go/systemone/v1/systemone` ·
> owner `github.com/james-gibson/le.ss`
>
> Executable scenarios: [features/le-ss-taskd-surface.feature](features/le-ss-taskd-surface.feature) ·
> Sheet rev 3 · surface as run by `monitor/cmd/taskd`

Isotope: `yS24-V-hcdWVo3XHA3Z9ViREUegeCDB89tCLqSunpmc` — derived from the linked feature; changing a step changes the token.

## §1 Identification

| field | value |
| --- | --- |
| surface id | `le-ss-taskd` (scheduled, non-listening task runner) |
| owner repo | `github.com/james-gibson/le.ss` |
| component | `monitor/cmd/taskd` and `monitor/internal/{usage,jev,forecast}`, Go, no third-party dependencies |
| endpoint | **none inbound**; the runner binds no port and accepts no caller |
| schedule | `launchd/install.sh` installs `io.le.ss.taskd`; `StartInterval` 1800 s, `RunAtLoad` true, one `-once -seed` pass per fire |
| first task | `forecast.usage`: read the OpenCode plan meters, the cycle spend, and a short recent window, ask `jev-1.14` typed questions, record an alarm and a proposed choice |
| scheduled spend | declared separately in [`le-ss-spend.md`](le-ss-spend.md); one request per pass; `usage.opencode.allowance` recorded in `forecast.json` |
| egress | `GET https://opencode.ai/inference/go/v1/usage`; `POST https://opencode.ai/inference/go/systemone/v1/systemone`; `opencode stats --json --cost --models --days <n>` (local exec) |
| keychain | `security find-generic-password -s <service> -a <account> -w`; defaults `jeb` / `oai`; value read from stdout, never argv |
| writes | `~/.config/le.ss/forecast.json`, `choice.json`, `alarms.json` (mode `0600`); queue under `~/.config/le.ss/tasks/` (`0700`) |
| start | `le-ss-taskd -once -seed`; `-dry-run` reads the meters and prints the state without a decision request |

## §2 Hazard identification

There is no served caller. The hazards are operator-scope effects of a scheduled
local command, not caller-exposed operations.

| class | present | why |
| --- | --- | --- |
| `R` read | **yes** | reads the plan meters, the local OpenCode usage store, and one keychain item |
| `C` compute | no | the runner performs fixed arithmetic; the decision is a remote typed model call, not local caller-supplied computation |
| `W` write | **yes** | writes a forecast, a choice record, an alarm snapshot, and queue files under `~/.config/le.ss/` |
| `E` egress | **yes** | two HTTPS calls to the operator-configured OpenCode inference base; no caller chooses the URL |
| `X` exec | **yes** | runs `opencode stats`, `security find-generic-password`, and through launchd the binary itself |
| `H` honeypot | no | no decoy or trust-marking tool |

### Economic hazard: scheduled spend

The paid decision request is a separate condition with its own sheet:
[`le-ss-spend.md`](le-ss-spend.md). That sheet declares the bound (one request
per pass, ≤4/day at the default 6-hour interval, ≈`0.026` USD/month ceiling),
the measured allowance, the self-spend against the monitored allowance, and the
alternative of not monitoring at all. This sheet records only that the runner
makes one request per pass and records the response's allowance.

**Verdict:** no inbound surface, no LAN or public bind, no caller authentication
because there is no caller. The egress allowlist is the operator-supplied base
URL; the default is `https://opencode.ai/inference/go`. A non-HTTPS base URL is
refused unless it is loopback, for local tests.

## §3 Composition

There is one task kind, `forecast.usage`. A queue file is a small JSON document:

```json
{"version":1,"id":"forecast-<unix>-<hex>","kind":"forecast.usage","created_at":"<rfc3339>","params":{"reason":"scheduled"}}
```

The complete action inventory:

| action | class | result |
| --- | --- | --- |
| `opencode stats --json --cost --models --days <n>` | `X`/`R` | cycle spend, sessions, steps, models; a second short window (`-recent-days`, default 7) gives the current rate |
| `GET /inference/go/v1/usage` | `E`/`R` | rolling, weekly, monthly meter `percent` + `resetsAt` |
| keychain read for the plan token | `X`/`R` | token in memory only |
| `POST /inference/go/systemone/v1/systemone` | `E` | typed `noul` / `score` / `choice` answers |
| write `forecast.json` | `W` | latest forecast, mode `0600` |
| write `choice.json` | `W` | latest proposed choice, mode `0600` |
| update `alarms.json` | `W` | `usage.limit` record, mode `0600` |

There is no task kind that repairs, raises a plan, enables Extra Usage, changes a
model, fetches an arbitrary URL, opens a socket, or executes caller-supplied
content. An unknown kind fails and is moved to `failed/`.

## §4 First-aid measures

| failure | result | recovery |
| --- | --- | --- |
| keychain item missing or access denied | task fails; no forecast, no false alarm | operator unlocks the item or sets `-keychain-service`/`-keychain-account`; the error does not include the value |
| plan meter returns `401`/`403` | task fails with a bounded status; no forecast | operator checks the key's Go coverage; no retry loop |
| model `jev-1.14` unavailable | task fails with the provider status; no forecast | operator confirms the model in the catalog and the plan tier |
| `opencode stats` missing or failing | task fails with a capped stderr detail; no forecast | operator supplies `-opencode` or fixes the local service |
| meters malformed or oversized | task fails; no forecast | operator inspects the upstream response; the body cap is 1 MiB |
| queue file malformed | the file moves to `failed/`; the pass reports it | operator fixes or removes the task |
| forecast write fails | task fails; the alarm snapshot is not updated | operator checks permissions under `~/.config/le.ss/` |
| last forecast is younger than `-min-interval` | no new task is seeded; no model call | operator runs a manual task or lowers the interval deliberately |

A failed task writes `<id>.error.txt` (capped at 4 KiB) and does not replace the
existing alarm state with a claimed clear.

## §5 Fire-fighting measures

- Stop the schedule: `launchctl bootout gui/$(id -u)/io.le.ss.taskd`.
- Stopping the schedule stops the scheduled spend: no LaunchAgent fire, no task
  seed, and no decision request. The last forecast remains readable.
- Stop one pass: terminate the foreground `le-ss-taskd`; the HTTP client and the
  child `opencode`/`security` commands are cancelled by `exec.CommandContext`.
- No listener is opened, so there is no port to close and no caller to drain.
- A task in `running/` after a hard kill is left for the operator; a later pass
  does not run two copies of the same file because the claim is an atomic rename.
- The last `forecast.json`, `choice.json`, and `alarms.json` remain local and mode
  `0600`. They are not deleted by stopping the runner.

## §6 Accidental-release measures

- The token is read from the keychain child's stdout, held in memory, and sent
  only in the `Authorization: Bearer` header of the two configured HTTPS calls.
  It is never placed in argv, an environment dump, a URL, a log, a forecast, a
  choice record, or an error. Error bodies are bounded and do not echo the token.
- The base URL is operator-supplied. A non-HTTPS URL is refused unless the host
  is loopback, so a typo cannot silently send the token over cleartext to a
  remote host.
- The runner is not a proxy: the queue cannot name a URL, a method, a header, a
  command, or an output path. The queue path itself is a flag.
- Writes are confined to `~/.config/le.ss/`; the queue and its subdirectories are
  `0700`, and the three state files are `0600`.
- No secret is written to the repository, `dist/`, or the served page. The
  runner is not part of the monitor's HTTP surface.
- A model response is recorded only as typed answers, probabilities, the billing
  source, and the request allowance; the raw response body is not stored.

## §7 Handling and storage

- Storage: `~/.config/le.ss/forecast.json` (latest forecast), `choice.json`
  (latest proposed choice), `alarms.json` (the shared alarm snapshot), and the
  queue (`tasks/`, `running/`, `done/`, `failed/`).
- The forecast and choice are single latest records, replaced atomically; they do
  not accumulate history. `done/` and `failed/` are pruned after seven days.
- The alarm snapshot is shared with `cmd/alarm-state`; `taskd` adds or replaces
  only `usage.limit` and preserves other alarms. It preserves the current-window
  acknowledgement when the cause is unchanged.
- No token, raw response, or caller-supplied content is stored. The evidence
  digest is a SHA-256 of the measured state and the typed answers.
- **Rung status: not enforced (no rung claimed).** The surface is a scheduled
  local command with no caller; the operator's schedule and keychain are the
  controls, not a 42i rung. The choice record selects one isotope token and
  names rejected alternatives; it is proposed, not chosen, and its verification
  is not claimed.

## §8 Exposure controls

| control | value |
| --- | --- |
| bind | none; no inbound socket |
| auth | none; no caller |
| egress | operator-configured base URL, default `https://opencode.ai/inference/go`; non-HTTPS refused unless loopback |
| scheduled spend | declared in [`le-ss-spend.md`](le-ss-spend.md); one request per pass; allowance recorded as `allowance_usd` |
| methods | `GET /v1/usage`; `POST /systemone/v1/systemone`; local exec only |
| request limits | per-request and per-command `-timeout` (default 60 s); 1 MiB response/body caps; 400-byte error detail; 4 KiB task error; one cycle stats read and one recent stats read per pass |
| schedule limits | one pass per LaunchAgent fire (1800 s); `-min-interval` 6 h before a new forecast is seeded; one decision request per pass |
| file limits | latest forecast and choice replaced; queue `done/`/`failed/` pruned after 7 days |
| secret handling | keychain read only; token in memory; never argv/log/state/error |
| remote reads | plan meters and typed decision only; no arbitrary URL fetch |

## §9 Physical and chemical properties

HTTPS over TCP to the OpenCode inference host; no inbound TCP and no DNS for
caller content. The local `opencode stats` command reads the operator's store and
prints JSON to stdout. The model response is JSON with `answers` and `usage`
fields. State files are JSON with a trailing newline, written via a temporary
file and rename.

## §10 Stability and reactivity

A pass is: seed if due, claim one task, run it, move it to `done/` or `failed/`.
A meter at 100% or `rate-limited` is a measured alarm; a projection is an
estimated alarm. A failed pass does not clear an existing alarm. A malformed
meter, a missing key, or a provider error stops the task, not the schedule; the
next fire tries again. A forecast younger than `-min-interval` suppresses a new
seed, so a 30-minute LaunchAgent does not become a 30-minute model bill.

## §11 Toxicological information

Operator-scope risks: run from a trusted checkout; do not point `-opencode` at an
untrusted executable; do not put a secret in the queue or a task file; do not
lower `-min-interval` without accounting for the model allowance; do not treat
the forecast as authority to raise a plan or enable Extra Usage. The alarm names
an owner action and `action.auto` is always false. An unmeasurable loss is
`unknown`, never zero.

Scheduled spend, including the alternative of not monitoring, is declared in
[`le-ss-spend.md`](le-ss-spend.md). This sheet's operator risk is the runner's
own posture: do not lower `-min-interval`, remove `-once`, or run the binary in
a loop without reading that sheet.

## §12 Ecological information

Two outbound HTTPS requests per forecast (usage + decision) and one local command.
No telemetry, discovery, webhook, callback, package install, or update check. The
decision request is itself charged to the allowance being forecast; the response's
`usage.opencode.allowance` is recorded. No inbound network footprint.

## §13 Disposal considerations

`launchctl bootout gui/$(id -u)/io.le.ss.taskd`, then remove
`~/.local/bin/le-ss-taskd` and `~/Library/LaunchAgents/io.le.ss.taskd.plist` if
the runner is retired. The state files under `~/.config/le.ss/` remain until the
operator removes them; they contain no token. Remove `done/` and `failed/` with
the queue if a clean slate is wanted. No other component is repaired or removed.

## §14 Transport information

Outbound HTTPS only. No TLS termination is provided; the client verifies the
host certificate through the standard Go HTTP client. No proxy, `Host` override,
`X-Forwarded-*`, or caller-supplied header is used. The base URL is a flag, not a
queue field. The keychain read is a local process call, not a network transport.

## §15 Regulatory information

This sheet is the le.ss pre-schedule declaration for `le-ss-taskd`. It covers a
non-listening scheduled runner, not an MCP surface. Sheet rev 3. Canonical
Gherkin: `sheets/features/le-ss-taskd-surface.feature`; validated with
`shell-to-gherkin/scripts/validate_spec.py`, canon token count **56**, parts
**9**; isotope `yS24-V-hcdWVo3XHA3Z9ViREUegeCDB89tCLqSunpmc`. Validation reported
**clean**; run it twice for stable identity when editing.

Implementation checks in `monitor/cmd/taskd/main_test.go` cover seeding,
atomic claim, done/failed movement, pruning, dry-run suppression of the model,
forecast/choice/alarm writes, `0600` modes, the token absent from state, the
minimum interval, `-fail`, unknown kinds, and the HTTPS-or-loopback base URL.
`monitor/internal/usage`, `internal/jev`, and `internal/forecast` tests cover
meter/report parsing, the cycle window, typed answer validation, the alarm
causes, and the choice record. Go tests and `go test -race` are the local
verification for this component; lab-safety Gherkin validation is separate.

Enforcement status: **enforced** in code for no listener, HTTPS-or-loopback base
URL, keychain read from stdout, no token in state/errors, queue atomic claim,
`0600`/`0700` modes, capped bodies/errors, the minimum interval, and one decision
request per pass; **declared** for operator discipline not to lower the interval,
point `-opencode` at an untrusted binary, or treat the forecast as authority. No
protection is claimed that the code does not enforce.

## §16 Other information

Sheet revision 3. Surface source `le.ss/monitor/cmd/taskd`; helpers
`le.ss/monitor/internal/{usage,jev,forecast}`; tests
`le.ss/monitor/cmd/taskd/main_test.go` and the internal package tests; launcher
`le.ss/monitor/launchd/install.sh`. The runner is declared before a LaunchAgent
is enabled, per le.ss's lab-safety contract.

**Declared vs actual:**

| claim | actual |
| --- | --- |
| no listener | binds no port; no inbound route |
| plan meter is authority | state says so; local spend is an approximate cross-check |
| keychain only | `security find-generic-password` reads the value from stdout; no argv/log/state |
| HTTPS or loopback | non-HTTPS base URL refused unless loopback |
| one decision per pass | one `POST /systemone/v1/systemone`; `-min-interval` 6 h |
| scheduled spend | declared in [`le-ss-spend.md`](le-ss-spend.md); one request per pass; `usage.opencode.allowance` recorded |
| bounded state | latest forecast/choice replaced; queue `done`/`failed` pruned after 7 days |
| no repair | alarm states an owner action; `action.auto` false; no plan/model/allowance change |
| proposal, not authority | choice record is `proposed`; `verification.verified` false |

Findings at this revision: the model `jev-1.14` is a decision model, not a chat
model; the runner calls the System One endpoint. The local spend can exceed the
plan meter because it includes models the plan does not cover; the state tells the
model to treat the meter as authoritative. No separate tracking issue is opened
for these explicitly declared limits.
