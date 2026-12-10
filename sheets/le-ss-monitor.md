# Safety Data Sheet — le.ss backing monitor (read-only loopback build + serve)

> **`le-ss-monitor`** · read-only HTTP · `GET/HEAD http://127.0.0.1:4173/le.ss/` ·
> health `GET /healthz`, readiness `GET /readyz`, status `GET /status`, alarms `GET /alarms` ·
> owner `github.com/james-gibson/le.ss`
>
> Executable scenarios: [features/le-ss-monitor-surface.feature](features/le-ss-monitor-surface.feature) ·
> Sheet rev 2 · surface as served by `monitor/main.go`

Isotope: `53N_EPBmIyjiOnkEyHhoy6YkwvG76baUgEH4y8NHeHg`

## §1 Identification

| field | value |
| --- | --- |
| surface id | `le-ss-monitor` |
| owner repo | `github.com/james-gibson/le.ss` |
| component | `monitor/` (server) and `monitor/cmd/alarm-state` (operator producer), Go, no third-party Go dependencies |
| endpoint | `http://127.0.0.1:4173/le.ss/` (`-addr`, loopback only; `-root`, repository root) |
| redirects | `GET /` and `GET /le.ss` → `/le.ss/`; `GET /le.ss` also means `GET /le.ss/` after redirect |
| auxiliary reads | `GET /healthz`, `GET /readyz`, `GET /status`, `GET /alarms`; `HEAD` is accepted on all reads |
| transport | HTTP/1.1; generated files, plain readiness text, or JSON; no MCP, session, upload, websocket, or streaming write |
| served output | files under `<root>/dist`, built for le.ss's `/le.ss/` base; callers cannot choose a root or output path |
| alarm state | `GET /alarms` reads the operator-local `~/.config/le.ss/alarms.json` (mode `0600`) written by `cmd/alarm-state`; a missing file is an empty alarm list; a malformed file is `500 alarms unavailable`; the monitor never writes, acknowledges, clears, or repairs an alarm |
| generated page | `GET /le.ss/` serves `dist/index.html`; `/le.ss/<file>` serves generated `<file>`; a missing page serves `dist/404.html` when present |
| build | `npm run build`, run in `<root>`, triggered once at startup and by local source changes; no caller-triggered rebuild |
| start | `go run . -root ..` from `monitor/`, or `npm run monitor` from the repository root; `-npm` selects the `npm` executable; `-alarms` selects the alarm state path; `-poll` selects source polling interval |

## §2 Hazard identification

For **callers of the served surface**, the only exposed hazard class is `R`
(read). The generated le.ss output, read-only monitor status, and operator-local
alarm state are returned.

| class | present | why |
| --- | --- | --- |
| `R` read | **yes** | generated output, health, readiness, build status, operator-local alarm state |
| `C` compute | no | no caller-supplied computation |
| `W` write | no | no caller-supplied file, state, repository, or output changes; no method other than `GET`/`HEAD` |
| `E` egress | no | the monitor adds no outbound request, proxy, callback, or caller-chosen upstream; no caller can cause egress |
| `X` exec | no | no caller can choose or start a process; no shell, tool invocation, or command endpoint |
| `H` honeypot | no | no decoy or trust-marking tool |

Separately, an operator starting this monitor in a trusted checkout accepts the
**local, operator-triggered `X`/`W` effects of `npm run build`**: it runs the
repository's checked build scripts and rewrites generated output, including
`dist/`. A local process with permission to change source can therefore trigger
a local rebuild, but a served caller cannot. Source-controlled build scripts
remain inside the operator's trusted checkout. The monitor itself adds no
network egress; `npm run build` is not `npm ci`, and package installation is not
performed.

The separate producer `cmd/alarm-state` is also operator-triggered, not a
served route. It runs `lezz auth status --json` (a live GitHub identity check),
classifies the result, and writes `~/.config/le.ss/alarms.json`. That is an
`X`/`E`/`W` action of the local operator command, not of the monitor or of any
served caller. The monitor only reads the resulting file at `GET /alarms`.

**Verdict:** read-only to callers and loopback-bound. No LAN or public exposure
is permitted. Build output must remain free of secrets; the publish guard checks
le.ss output, but this monitor is not a secret scanner for `npm` console output.

## §3 Composition

No MCP tools are exposed. The exposed read-only HTTP operations are classed `R`
for the lab-safety sheet format; they are not MCP tools. Operation inventory:

| operation | class | result |
| --- | --- | --- |
| `GET /le.ss/` | `R` | generated output |
| `GET /healthz` | `R` | readiness |
| `GET /readyz` | `R` | readiness |
| `GET /status` | `R` | build status |
| `GET /alarms` | `R` | operator-local alarm state |

The complete route inventory is:

| route | method | result |
| --- | --- | --- |
| `/` | `GET`, `HEAD` | temporary redirect to `/le.ss/` |
| `/le.ss` | `GET`, `HEAD` | temporary redirect to `/le.ss/` |
| `/le.ss/` | `GET`, `HEAD` | `dist/index.html` |
| `/le.ss/<path>` | `GET`, `HEAD` | generated file at `dist/<path>`, directory `index.html`, or generated `404.html`; no directory listing |
| `/healthz` | `GET`, `HEAD` | `200 ok` when last build succeeded and `dist/index.html` exists; `503 not ready` otherwise |
| `/readyz` | `GET`, `HEAD` | same readiness contract as `/healthz` |
| `/status` | `GET`, `HEAD` | JSON build status; no repository root or output paths |
| `/alarms` | `GET`, `HEAD` | JSON alarm state read from the operator-local alarm file; missing file is `{"alarms":[]}`; malformed file is `500 alarms unavailable` without the path or parse detail |

`POST`, `PUT`, `PATCH`, `DELETE`, `OPTIONS`, and every other method receive
`405`, `Allow: GET, HEAD`. There is no route for process control, shell,
file-write, build triggering, proxying, egress, secret retrieval, or hidden
tooling.

`/status` fields are `state` (`building`, `ok`, `failed`), `ready`, `serving`,
`building`, `mount`, `last_build_started_at`, `last_build_finished_at`,
`last_build_duration_ms`, `last_error`, and `last_output`. `ready` requires both
`state == ok` and `dist/index.html`. `serving` only says `dist/index.html`
exists; it does not mean the latest rebuild passed. `last_output` is replaced on
each rebuild and capped at 32 KiB; no history accumulates. `last_output` is
what `npm run build` printed, not a monitor-added secret and not a sanitized
transcript; do not print secrets in a checked build.

`/alarms` fields are `generated_at`, and `alarms[]` records with `id`, `cause`,
`state` (`active`, `clear`, `unknown`), `title`, optional non-secret `subject`,
`observed_at`, `first_seen_at`, `observed`, `source`, `scope`, `action`, `risk`,
`repeat`, and `ack`. The risk block carries `level`, `expected_loss` (`unit`,
`low`, `high`), `confidence`, `horizon`, `basis`, `affected`, and `not_affected`.
The record is produced by `cmd/alarm-state`, not by a caller. `observed` is a
normalized evidence string; token-shaped strings are redacted by the producer
and the read is bounded to 1 MiB. The route exposes no write, acknowledge,
clear, or repair operation.

## §4 First-aid measures

| failure | caller result | recovery |
| --- | --- | --- |
| no `dist/index.html` or other generated output | `404`, generated `dist/404.html` when available | operator runs or fixes `npm run build`; served callers cannot trigger it |
| invalid or `..` output path, symlink escape, or path outside `dist` | `404`; no outside bytes are returned | operator corrects output; served callers cannot address arbitrary files |
| unsupported method | `405`, `Allow: GET, HEAD` | retry with `GET` or `HEAD` |
| non-loopback `-addr` | process refuses to start before listening | rebind to `127.0.0.1`, `127.0.0.2`, `localhost`, or `[::1]`, with a port; no admission layer exists for LAN exposure |
| `npm` missing or not on `PATH` | `/status.state == failed`, `last_error`, capped `last_output`; `/healthz` and `/readyz` return `503` | operator sets `-npm` or supplies `npm`/Node on `PATH`, then changes source or restarts |
| `npm run build` fails | `/status.state == failed`, `last_error`, capped `last_output`; readiness `503`; process keeps watching | operator reads `/status`, fixes source/build, saves a watched source change or restarts; a failed rebuild never sets `ready` |
| alarm state file missing | `/alarms` returns `200 {"alarms":[]}` | operator runs `go run ./cmd/alarm-state` to record the condition; no served caller can create it |
| alarm state file malformed or oversized | `/alarms` returns `500 alarms unavailable`; no path or parse detail is echoed | operator inspects the operator-local file and `cmd/alarm-state` output; no served caller can repair it |
| source scan error | unreadable entries are skipped; if observed source disappears or changes, a rebuild may trigger; serving continues; process keeps watching | operator checks local permissions and source tree; no caller recovery route |
| shutdown during rebuild | local build command is canceled; no caller-triggered work remains | operator restarts after fixing the cause |

Errors do not echo caller-supplied paths, commands, upstreams, or secrets. A
failed rebuild is reported, not converted to a claimed `ok`.

## §5 Fire-fighting measures

Kill the process (for example `kill <pid>`, or interrupt the foreground `npm run
monitor`). Serving, source watching, health endpoints, and a rebuild in progress
stop. `exec.CommandContext` kills the directly spawned `npm` process on
shutdown; it does not promise killing every `npm`/Node child in a process tree.
On a rebuild interrupted by shutdown, restoration of previous output is
attempted when `npm` returns a failed rebuild; process-tree termination and OS
restoration cannot be promised. An operator can verify no child build process
remains and inspect `dist`. No daemon, caller-triggered job, background upload,
persistent in-memory history, or accumulated log remains. The alarm state file
at `~/.config/le.ss/alarms.json` is written by the separate `cmd/alarm-state`
producer; killing the monitor neither creates nor removes it.

- Before rebuilding, existing generated `dist/` is renamed aside in the same
  filesystem. On checked-build error, partial output is removed and previous
  output is restored when local rename/remove operations succeed; no previous
  output leaves no output. `state=failed`, readiness is not claimed, and the
  checked-build `last_error` + `last_output` are recorded. If restoration itself
  fails, its error is joined into `last_error`; no silent claim. With no previous
  `dist`, failed output is removed when possible. Successful rebuild backups are
  removed after output is written. Backup temp names are outside watched source
  and `dist`. A `os.RemoveAll(backup)` cleanup error after an otherwise
  successful checked build sets `state=failed`; it does not undo otherwise valid
  `dist`. Concurrent reads are not promised an atomic view during rebuild;
  checked-build *failure* restores previous output rather than claiming success.
- No request rate limit is added because loopback reads are bounded in method
  and path, and requests cannot start work. The operator should still not expose
  this process beyond loopback.
- Remove nothing in `src/`, `scripts/`, `public/`, or generated output except by
  restoring a known-good checkout and rebuilding; callers cannot remove anything.

## §6 Accidental-release measures

- Bind only `127.0.0.1`, `127.0.0.2`, `localhost`, or `[::1]`. Empty host,
  `0.0.0.0`, `[::]`, public IPs, DNS names other than `localhost`, and malformed
  addresses are refused before listening. There is no `--allow-non-loopback`.
- No caller can choose `root`, `dist`, `mount`, output name, command, argument,
  environment, URL, upstream, method, or content. `safeJoin` rejects `..`,
  absolute paths, NUL, backslash escapes, symlink escape, and any resolved path
  outside `dist`. Directory listing is disabled. Missing output does not fall
  back to arbitrary files.
- No authentication is required because the served content is local public
  generated output, operator-local alarm state, and no mutation exists; loopback
  scope is the boundary. Do not place secrets in `dist`, `src`, `scripts`,
  `public`, or build output. The alarm producer redacts token-shaped evidence and
  caps the detail, but the alarm file remains operator-local and must not contain
  a credential value.
- The monitor adds no secrets, credentials, repository paths, logs, telemetry,
  or honeypots. It reads `os.Environ()` only to pass the operator's environment
  to `npm`; no environment values are returned. `last_output` can repeat what
  `npm` itself prints; operators must not print secrets. `/alarms` content is not
  caller-written: a caller cannot add, change, acknowledge, or clear a record.
- Untrusted callers cannot affect builds by HTTP. A party who can already write
  trusted source can trigger `npm run build` indirectly; that party is not a
  remote served caller. Source-controlled `npm` scripts are operator-trusted.

## §7 Handling and storage

- Storage scope is in-memory build status, generated output under `<root>/dist`,
  produced by `npm run build`, and a read-only view of the operator-local alarm
  file at `~/.config/le.ss/alarms.json` (mode `0600`). The monitor creates no
  state file, log file, cache of caller requests, secret store, or persistent
  history. The alarm file is written by `cmd/alarm-state`, not by the monitor.
  `-alarms` may select a different local path; the caller cannot choose it.
- Build artifacts are generated, not caller-supplied. le.ss itself remains
  read-only for served callers. The repository's normal `.gitignore` ignores
  `dist`; no caller can alter it.
- Minimum rung: no MCP isotope rung is claimed. As an HTTP read-only loopback
  surface, it needs no caller authentication; any future exposure beyond
  loopback, mutation route, MCP tool, egress, or caller-triggered process
  requires revision of this sheet and appropriate admission controls.
- Source polling reads local metadata for `index.html`, `package.json`,
  `package-lock.json`, `vite.config.ts`, `tsconfig.json`, `tsconfig.app.json`,
  `tsconfig.node.json`, `components.json`, and regular files under `src/`,
  `scripts/`, `public/`. Changes are detected by name, size, and mtime;
  `dist/`, `.prerender`, `.smoke`, `.git`, `node_modules`, and monitor source
  changes are not watched outputs. A package-lock change rebuilds but does not
  run `npm ci`.

## §8 Exposure controls

| control | value |
| --- | --- |
| bind | explicit loopback only; default `127.0.0.1`; no `0.0.0.0`, `[::]`, LAN, public, or hostname exposure beyond `localhost` |
| port | `-addr` `host:port`; operator-chosen port; no caller-chosen routing |
| auth | none; read-only loopback; no caller mutation; no credentials |
| methods | `GET`, `HEAD` only; `405` otherwise |
| content | generated output under `dist`; operator-local alarm state as JSON; no arbitrary files; no directory listing; no source maps added; no caller-written response content |
| headers | `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, `Cache-Control: no-cache` on generated output, `no-store` on health/status/alarms and rejected methods; no CORS header |
| request limits | `ReadHeaderTimeout` 5 s, `ReadTimeout` 10 s, `WriteTimeout` 30 s, `IdleTimeout` 60 s, `MaxHeaderBytes` 1 MiB; no caller-controlled work means no caller-triggered resource accumulation |
| output limits | `last_output` capped at 32 KiB per rebuild and replaced; alarm state read capped at 1 MiB; no per-request output accumulation |
| egress | none added; no outbound proxy, telemetry, discovery, webhooks, cloud catalog, or caller URL fetch |
| remote caller reads | generated public le.ss output; `/healthz`, `/readyz`, `/status`; `/alarms` (operator-local alarm state); no source, secrets, environment, repository paths, logs outside capped `last_output`, or arbitrary files |

## §9 Physical and chemical properties

Plain HTTP over TCP on loopback. Requests are stateless; no session, cookie,
token, CSRF surface, websocket, SSE, chunked upload, or POST body is accepted.
`GET` returns bytes or JSON; `HEAD` returns headers without body. `GET /alarms`
returns JSON. Static content type is derived from generated file extension.
Generated page URLs use le.ss's `/le.ss/` base. `Content-Length` is set for
`/status`, `/alarms`, generated `404.html`, and where Go's `http.ServeFile` sets
it for generated output; otherwise normal Go HTTP framing applies. No DNS or
external route is configured.

## §10 Stability and reactivity

A successful `npm run build` sets `state=ok`; a failed build sets
`state=failed`, `last_error`, capped `last_output`, and clears readiness.
During rebuild `state=building`. Builds run one at a time. Source changes are
coalesced; a change during a build causes one additional checked rebuild when
needed. A failed rebuild does not stop source watching; a later source change
can rebuild. No per-event history accumulates.

Before the first build completes, `/healthz`, `/readyz`, and readiness are
`503`; `/status` remains readable. `/alarms` remains readable independently of
build state: a missing alarm file returns `200 {"alarms":[]}`, and a malformed
or oversized file returns `500 alarms unavailable`. A source scan error does not
crash serving. A server error stops the process. Shutdown cancels watching and
serving. A failed rebuild removes partial output and restores previous output
when local rename/remove operations succeed; `ready` is not claimed. Restoration
OS errors are recorded rather than hidden. No atomic view for concurrent callers
during an in-flight rebuild is claimed; what is promised is restoration on
checked-build error when restoration itself succeeds.

## §11 Toxicological information

No hazardous caller-exposed tools exist. Risks are operator-scope: run only in a
trusted checkout; do not place secrets in served or printed build output; do
not expose loopback service to other hosts; do not point `-root` at an untrusted
repository; do not override `-npm` with an untrusted executable. Build scripts
in `package.json`, Vite plugins, and local source are code with local process
and filesystem privileges once the checked `npm run build` runs. Serving
generated output does not sanitize what the checked build emits; le.ss's
`scripts/verify-publish.mjs`, part of `npm run build`, checks le.ss output but
does not make arbitrary untrusted output safe. The alarm record is not authority
to repair a condition: it states a risk and an owner action, and `action.auto` is
always false. An unmeasurable expected loss is `unknown`, not zero; a high risk
escalates the alarm, never the fix. The operator-local alarm file should remain
mode `0600` because its basis may quote an upstream error string.

## §12 Ecological information

No monitor-added egress footprint. No DNS lookup for caller content, external
IP, cloud, telemetry, package install, update check, upstream proxy, webhook,
callback, or remote cache. `npm run build` runs le.ss's local checked build,
not `npm ci`; any egress by an operator-modified build script is not added by
this monitor but remains operator responsibility. Caller requests cause no
outbound contact. The separate operator-run `cmd/alarm-state` producer invokes
`lezz auth status --json`, which performs a live GitHub identity check; that
egress belongs to the operator-triggered producer, not to a served caller or to
the monitor.

## §13 Disposal considerations

Terminate the process. Stop serving, watching, health endpoints, and rebuilds.
No caller request can restart it. The monitor writes no persistent state. The
separate alarm state file at `~/.config/le.ss/alarms.json` remains until the
operator removes it; the monitor neither creates nor deletes it, and no caller
can clear or acknowledge a record. No secrets are retained in a monitor state
file. Generated `dist/`, `.prerender`, or `.smoke` output produced by builds can
be removed by the operator; `.smoke` is not used by this monitor. A rebuild in
progress is canceled on shutdown; generated output is not rolled back. Removing
generated output does not remove source. No cleanup command for other people's
work is provided.

## §14 Transport information

Only `tcp` loopback listeners are valid. `net.SplitHostPort` requires `host:port`.
`127.0.0.1`, other `127.0.0.0/8` loopback addresses accepted by `net.ParseIP`,
`localhost`, and `[::1]` are permitted; `localhost` resolves locally by the
operating system but no external route is created. No explicit external DNS,
TLS, proxy, `Host`-based routing, `X-Forwarded-For`, `Forwarded`, or upstream
trust is used. `Host` and `X-*` request headers are not consulted for routing,
authorization, build triggering, or output paths. `Referer` is suppressed.
TLS is not added; exposure beyond loopback is refused rather than made safe.

## §15 Regulatory information

This sheet is the required le.ss pre-serving declaration. It covers a read-only
loopback HTTP surface, not an MCP surface; no MCP isotope claim is made.
Sheet rev 2. Canonical Gherkin:
`sheets/features/le-ss-monitor-surface.feature`; validated with
`shell-to-gherkin/scripts/validate_spec.py`, canon token count **101**, parts
**17**; isotope `53N_EPBmIyjiOnkEyHhoy6YkwvG76baUgEH4y8NHeHg`. Validation
reported **clean**; run it twice for stable identity when editing.

Implementation checks in `monitor/main_test.go` cover loopback refusal,
GET/HEAD-only behavior, 405/404 behavior, read-only status, health readiness,
path traversal, symlink escape, generated 404 output, safe joins, capped output,
failed builds, successful builds using a fake `npm`, source scanning, source
change triggering, build arguments `run build`, no output accumulation, no repo
paths in `/status`, no extra public fields, and `/alarms` read-only behavior,
empty missing state, malformed-state refusal without path detail, and HEAD with
no body. `monitor/internal/alarm/alarm_test.go` covers the alarm record, risk
block, acknowledgement window, first-seen preservation, cause change, evidence
redaction, oversized-state refusal, and snapshot storage. Go tests and
`go test -race` are the local verification for this component; lab-safety
Gherkin canonical validation is separate.

Enforcement status: **enforced** in code for loopback binding, method limits,
read-only routes, safe output resolution, source-watch rebuild, health/status,
capped output, and no caller-supplied process/egress inputs; **declared** for
operator discipline not to expose loopback, place secrets in output, or run an
untrusted checkout. No protection is claimed that the code does not enforce.

## §16 Other information

Sheet revision 2. Surface source `le.ss/monitor/main.go`; tests
`le.ss/monitor/main_test.go` and `le.ss/monitor/internal/alarm/alarm_test.go`;
alarm producer `le.ss/monitor/cmd/alarm-state`; launcher `npm run monitor` in
le.ss; standalone Go module `le.ss/monitor`. Required sheet created before
serving, per le.ss's lab-safety contract.

**Declared vs actual:**

| claim | actual |
| --- | --- |
| read-only callers | only `GET`/`HEAD`; `POST/PUT/PATCH/DELETE/OPTIONS` → 405; no mutation route |
| loopback only | non-loopback `-addr` refused; default `127.0.0.1:4173` |
| serve le.ss | `dist/` served at `/le.ss/`; `/` and `/le.ss` redirect; generated `404.html` for misses |
| watch + rebuild | source scan triggers `npm run build`; no HTTP build trigger; one rebuild at a time |
| health | `/healthz`, `/readyz`, `/status`; readiness requires latest build `ok` + `dist/index.html` |
| alarms | `/alarms` reads operator-local state; missing → `{"alarms":[]}`; malformed/oversized → `500` without path or parse detail; no write, ack, clear, or repair route |
| no egress | no monitor-added outbound; no caller-chosen upstream; `npm run build`, not `npm ci` |
| no secrets added | no monitor-injected secrets or repo paths; `last_output` can repeat `npm` output; operator keeps secrets out |
| generated output | `npm run build` writes `dist`; called by source changes and startup; caller cannot choose output |
| no accumulation | only last status; `last_output` replaced and capped; no persistent log or history |
| no extra served route | route inventory in §3 is complete; no `/build`, `/trigger`, `/exec`, `/file`, `/proxy`, `/upload`, `/mcp`, or `/admin` |

Findings at this revision: none known between sheet and code. `Serving` and
`Ready` are intentionally distinct; `Serving` does not claim a successful
latest rebuild. Checked-build errors restore previous output when possible;
partial output is removed when possible; readiness is still not claimed. No
atomic concurrent view during rebuild, unconditional restoration after OS
failure, or secret redaction of `npm` output is claimed. No separate tracking
issue is opened for these explicitly declared limits.
