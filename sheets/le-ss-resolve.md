# Safety Data Sheet — le.ss resolve MCP (read-only authority guard)

> **`le.ss-resolve`** · MCP JSON-RPC · stdio by default, or `POST http://127.0.0.1:<port>/mcp` ·
> health `GET/HEAD /healthz` · protocol `2024-11-05` ·
> owner `github.com/james-gibson/le.ss`
>
> Executable scenarios: [features/le-ss-resolve-surface.feature](features/le-ss-resolve-surface.feature) ·
> Sheet rev 1 · surface as served by `monitor/cmd/resolve-mcp`

Isotope: `3s6Ya59nPVqbsgzavbvREU6rI0AcBBId30fxpdz3B9g` — derived from the linked feature; changing a step changes the token.

## §1 Identification

| field | value |
| --- | --- |
| surface id | `le.ss-resolve` (MCP face of the le.ss authority guard) |
| owner repo | `github.com/james-gibson/le.ss` |
| component | `monitor/cmd/resolve-mcp` (service), `monitor/internal/authority` (guard), `monitor/internal/sds` (declared verifier), `monitor/internal/loopback` (bind check), Go, no third-party dependencies |
| endpoint | stdio JSON-RPC by default; `-addr` selects a loopback HTTP listener, e.g. `http://127.0.0.1:<port>/mcp` |
| health | `GET /healthz`, `HEAD /healthz` → `200 ok`; no readiness route |
| transport | MCP JSON-RPC 2.0 over newline-delimited stdio, or `POST /mcp`; `GET /mcp` is `405 Allow: POST` |
| protocol version | `2024-11-05` |
| server name | `le.ss-resolve` (from `initialize` → `serverInfo`) |
| start | `le-ss-resolve-mcp -manifest <path> -claim <path>`; optional `-sds <path>`, `-addr <host:port>`, `-transport direct\|compiled\|broker` |
| tools | 3 fixed read tools (`resolve.observe`, `resolve.plan`, `resolve.receipt`); no dynamic registration |

## §2 Hazard identification

For **callers of the served surface**, the only exposed hazard class is `R`
(read). The service returns the guard's decision; it does not act on it, start a
process, write state, or contact another endpoint.

| class | present | why |
| --- | --- | --- |
| `R` read | **yes** | returns a decision computed from the manifest, claim, isotope, handshake, and verification |
| `C` compute | no | the rule evaluation and composition hash are a fixed, bounded function; no caller-supplied code, script, or workload runs |
| `W` write | no | no caller-supplied file, state, repository, output, alarm, or claim change; no fix or lifecycle tool |
| `E` egress | no | no outbound request, proxy, callback, webhook, or caller-chosen upstream |
| `X` exec | no | no process, shell, command, or argument endpoint; the service starts nothing |
| `H` honeypot | no | no decoy or trust-marking tool |

The manifest, claim, and safety data sheet are **operator-supplied local
documents**, loaded before serving. A served caller cannot choose or replace
them. The guard reads the resolved decision only; it is not a repair path.

**Verdict:** read-only to callers and loopback-bound when HTTP is selected. No LAN
or public exposure is permitted. The decision is authority evidence, not
authority to act: a caller still has to perform the action it was allowed to
request, under its own verified path.

## §3 Composition

The complete served tool set is three read actions. An action the published
manifest does not declare is not invented by the transport; `tools/list` skips it
and `tools/call` refuses it.

| tool | class | inputs | result |
| --- | --- | --- | --- |
| `resolve.observe` | `R` | `target`, `isotope`, `verification`, optional `composition_hash`, `alarm`, `grant`, `explicit_request`, `auto` | guard decision JSON: allowed, kind, code, reason, class, warnings, composition hash |
| `resolve.plan` | `R` | same request shape | guard decision JSON for a plan request; no plan is executed |
| `resolve.receipt` | `R` | same request shape | guard decision JSON for a receipt request; no receipt is minted |

`initialize`, `notifications/initialized`, `ping`, `tools/list`, and `tools/call`
are the MCP methods. `notifications/initialized` is silent; `ping` answers
`{"pong":true}`; an unknown method is `-32601`.

**Absent on purpose:** `resolve.fix`, `lifecycle.*`, process launch, cluster
create, alarm acknowledge/clear/repair, proxy, upload, and admin. The published
resolution block declares only the three read actions. A fix tool is added only
after its guard and manifest declaration are deployed; a transport must not
serve a wider action than the manifest publishes.

## §4 First-aid measures

| failure | caller result | recovery |
| --- | --- | --- |
| missing `-manifest` or `-claim` | process refuses to start before serving | operator supplies both local documents; no caller route |
| manifest or claim malformed | process refuses to start | operator corrects the document; the error names the document, not a caller value |
| unknown tool | JSON-RPC `-32602` invalid params | use one of the three declared tools |
| action absent from the manifest | JSON-RPC `-32602` action not declared | the surface follows the manifest; no caller can add an action |
| missing isotope | JSON-RPC `-32602` isotope is required | supply a signed isotope; the guard never invents one |
| denied decision | `result.isError` with the decision JSON | read the code and reason; a denial is a decision, not a transport fault |
| `path-needed` decision | `allowed` for read with a warning, `missing[]` names the gap | supply the missing scope, capability, or target path |
| `wobble` decision | `retry:false`; freeze the caller | do not retry; resolve the nonce or composition mismatch out of band |
| non-loopback `-addr` | process refuses to start before listening | bind `127.0.0.1`, `127.0.0.2`, `localhost`, or `[::1]` with a port |
| message over 1 MiB | HTTP `400`, stdio scanner error | send one bounded JSON-RPC message per line |
| malformed JSON | HTTP `400`/stdio `-32700` parse error, service keeps serving | resend a well-formed message |
| verifier absent or failing | read continues with a warning; resolve/lifecycle is denied | operator supplies a valid `-sds`; no caller can weaken the verifier |

Errors do not echo the manifest path, claim path, environment, or a secret. A
refusal is reported as a decision and is not converted into an allow.

## §5 Fire-fighting measures

| control | status |
| --- | --- |
| manifest required before serving | enforced |
| seed/claim required before serving | enforced |
| signed isotope required per call | enforced |
| slow verification required unless an unexpired optimization grant exists | enforced |
| one guard for every transport | enforced |
| loopback-only HTTP bind | enforced |
| read-only tool set; no fix or lifecycle tool | enforced |
| no auto-fix; an alarm and explicit request or named grant are required for non-read | enforced |
| child claim may narrow, never widen | enforced |
| composition hash binds claim and isotope | enforced |
| 1 MiB message cap and bounded read | enforced |
| cryptographic isotope signature | declared — the current `-sds` verifier compares a declared JSON record (id, capabilities, rung, signature string); it is not a public-key signature check |

Kill the process (or close stdin) to stop serving. No daemon, caller-triggered
job, background upload, or persistent history remains. The service writes no
state file; the decision is returned to the caller and is not stored.

## §6 Accidental-release measures

- Bind only `127.0.0.1`, `127.0.0.2`, `localhost`, or `[::1]`. Empty host,
  `0.0.0.0`, `[::]`, public IPs, DNS names other than `localhost`, and malformed
  addresses are refused before listening. There is no `--allow-non-loopback`.
- No caller field selects the manifest, claim, safety data sheet, transport,
  executable, argument, environment, upstream, path, or file. The `target` is
  data checked against the declared scope; it is never a command or a path.
- The claim is the second required document. A missing claim is a warning for a
  known read action and a denial for anything else. A missing manifest is the
  same fail-warning shape. Neither is silently replaced by a default claim.
- Capability widening is a hard denial: a request may not declare a capability
  the claim does not grant, an isotope may not carry one the claim lacks, and a
  child may not widen its parent's authority, rung, scope, slots, defaults, or
  lease. A child scope must be covered by the parent; a scope wildcard may not be
  widened.
- Isotope identity, rung, and capability set must match the claim and the SDS.
  Mode escalation above the declared class is denied. An unknown transport is
  not a fourth path.
- No secrets are added. The service reads local documents and returns the
  decision; it does not read `os.Environ()` for caller content and does not echo
  document contents. A malformed document error may name the document path on
  stderr at startup, before any caller is served.
- A composition-hash mismatch and a nonce mismatch are wobbles: the caller
  freezes and does not retry. A verified result is still required; a fast
  optimization does not bypass verification.

## §7 Handling and storage

The guard is a pure decision function. For every call it checks, in order:

1. the manifest exists and resolution is enabled;
2. the action is declared, with a known class and a non-negative minimum rung;
3. a requested mode does not exceed the declared class;
4. the seed/claim exists, its lease has not expired, and a non-read action has
   `authority=true`;
5. the claim rung, scope, and declared target cover the request;
6. a child claim does not widen its parent;
7. the claim, request, and isotope each carry the capability atoms the action
   requires, and none exceeds the claim;
8. the isotope identity, rung, and capabilities match the claim;
9. the injected SDS verifier accepts the isotope (or, for read, the warning is
   recorded);
10. the composition hash matches when the caller supplied one;
11. the transport is `direct`, `compiled`, or `broker`, with a peer and a nonce;
12. verification is `slow` (default) or `fast` with an unexpired optimization
    grant, and either way `verified=true`;
13. a non-read action has an alarm, an explicit request or named grant, and no
    `auto` unless the manifest explicitly allows it.

Minimum rung: `R` → rung 0. Status: enforced — a read below the minimum continues
only with a warning, and any non-read action is denied; this surface serves no
non-read tool, and the published manifest carries no resolve or lifecycle action.

The claim/isotope pair is the authority. `authority=false` is a local
development claim: observe, plan, and receipt continue with a warning, and any
resolve or lifecycle action is denied. A claim with a lease is bounded by it; a
child lease must end no later than its parent's.

Storage is in-memory: the loaded manifest, claim, and optional SDS. The service
creates no state file, log file, cache of caller requests, or persistent history.
The composition hash is returned, not stored. `-transport` is a declaration for
the guard, not an authority source.

## §8 Exposure controls

| control | value |
| --- | --- |
| bind | stdio by default; explicit loopback only for `-addr`; no `0.0.0.0`, `[::]`, LAN, public, or hostname exposure beyond `localhost` |
| port | operator-chosen `host:port`; no caller-chosen routing |
| auth | none at the transport; the guard checks manifest, claim, isotope, handshake, and verification per call; no credential is accepted or returned |
| methods | stdio JSON-RPC; HTTP `POST /mcp` only; `GET`/`HEAD /healthz`; `GET /mcp` → `405 Allow: POST` |
| content | the guard's decision JSON; no manifest, claim, environment, path, or secret is echoed |
| headers | `Content-Type: application/json`, `Cache-Control: no-store`, `X-Content-Type-Options: nosniff` on JSON responses; no CORS header |
| request limits | `MaxHeaderBytes` 1 MiB; `ReadHeaderTimeout` 5 s, `ReadTimeout` 10 s, `WriteTimeout` 10 s, `IdleTimeout` 60 s; body and stdio message capped at 1 MiB |
| output limits | one decision per call; no accumulation |
| egress | none added; no outbound proxy, telemetry, discovery, webhook, cloud catalog, or caller URL fetch |
| remote caller reads | the decision for the three declared read actions; no fix, lifecycle, file, secret, or state read |

## §9 Physical and chemical properties

MCP JSON-RPC 2.0. Over stdio the framing is one JSON object per line on stdin
and one response per line on stdout; blank lines are ignored. Over HTTP the
request is a single JSON object in `POST /mcp`; a notification is `202` with no
body; a malformed or oversized body is `400`; `GET`/`PUT`/`DELETE` are `405`.
`GET/HEAD /healthz` returns `ok`. Requests are stateless: no session, cookie,
token, CSRF surface, websocket, SSE, chunked upload, or server-side call history.
A fresh random nonce is generated for each tool call; the caller supplies the
target, isotope, and verification. No DNS or external route is configured.

## §10 Stability and reactivity

A malformed JSON line is a parse error and the service keeps serving. An unknown
method is `-32601`; an unknown tool, undeclared action, or invalid arguments are
`-32602`; an internal nonce or encoding failure is `-32603`. A notification gets
no response. A denied call returns `result.isError=true` with the decision; it is
not a transport failure. A wobble sets `retry:false` and the caller must freeze.
A bad message never changes the rule path, and a failed signature never becomes a
successful fix. stdout carries only JSON-RPC responses; startup and listener
messages go to stderr. A server error stops the HTTP listener; stdio ends on EOF.
Shutdown is bounded (5 s for HTTP) and cancels in-flight requests. No per-event
history accumulates.

## §11 Toxicological information

The hazardous minority, in detail:

- **`authority=false` claim (`R` under a development claim)** — read continues
  with a warning; resolve and lifecycle are denied. A successful read is not
  authority to act.
- **Unverified or missing isotope (`R`)** — read continues with a warning and
  records that the signature was not verified; resolve and lifecycle are denied.
  The published surface serves no non-read action, so this warning cannot become
  a fix.
- **Capability widening (`R`)** — a request, isotope, or child claim that exceeds
  the granted capability atoms is denied. The composition hash binds the claim
  and isotope; a decomposition changes the hash.
- **Composition or nonce mismatch (`R`)** — `wobble` with `retry:false`; the
  caller freezes. A mismatch is a locator, not a transient error.
- **`auto` (`R`)** — denied for a non-read action unless the manifest explicitly
  allows it. Known problems are never auto-fixed; an active alarm, an explicit
  request or named grant, and a named action are required.
- **Target injection (`R`)** — `target` is checked against the declared scope and
  targets; it is not a command, URL, path, or query. No caller field reaches a
  process or an upstream.
- **Claim secrecy (`R`)** — the claim is a local input, not a caller-readable
  document. The decision names the action and the missing authority, not a
  credential or the claim body.

No fix or lifecycle tool exists on this surface. An alarm record is not authority
to repair: the monitor may observe it, but `GET /alarms` is read-only and the
resolver has no acknowledge, clear, or repair operation.

## §12 Ecological information

No egress footprint. The service reads the operator-supplied manifest, claim,
and optional safety data sheet from local files and computes a decision. It makes
no DNS lookup, external request, package install, update check, telemetry call,
webhook, callback, or remote cache read. A caller request causes no outbound
contact. If an operator starts the service with a document path on a network
filesystem, that filesystem is the operator's choice, not a caller-chosen
upstream.

## §13 Disposal considerations

Terminate the process or close stdin. Serving and reading stop; no caller request
can restart it. The service writes no persistent state, so there is no resolver
file to remove, no decision cache to expire, and no alarm to clear. The manifest,
claim, and SDS remain wherever the operator put them; the service neither creates
nor deletes them. No secret is retained in a service-owned file. No cleanup
command for other people's work is provided.

## §14 Transport information

Only `tcp` loopback listeners are valid for `-addr`. `net.SplitHostPort` requires
`host:port`; `127.0.0.1`, other `127.0.0.0/8` loopback addresses accepted by
`net.ParseIP`, `localhost`, and `[::1]` are permitted. `localhost` resolves
locally by the operating system, but no external route is created. An empty
`-addr` selects stdio and opens no listener. No TLS, proxy, `Host`-based routing,
`X-Forwarded-For`, `Forwarded`, or upstream trust is used. `Host` and `X-*`
headers are not consulted for routing, authorization, or document selection. TLS
is not added; exposure beyond loopback is refused rather than made safe.

## §15 Regulatory information

This sheet is the le.ss pre-serving declaration for a read-only MCP surface. The
canonical Gherkin is
`sheets/features/le-ss-resolve-surface.feature`; validated with
`shell-to-gherkin/scripts/validate_spec.py`, canon token count **117**, parts
**17**; isotope `3s6Ya59nPVqbsgzavbvREU6rI0AcBBId30fxpdz3B9g`. Validation
reported **clean** twice for stable identity. Sheet rev 1.

The surface is one guard and three transports. `direct` is a verified ADHD call,
`compiled` is the in-process Go package, and `broker` is lezz. All three call the
same `authority.Guard`; a new transport cannot acquire a weaker rule set. The
guard consumes the published `resolution` block of the lab-safety manifest, and
the published block currently declares only `resolve.observe`, `resolve.plan`,
and `resolve.receipt` (class `read`, rung 0). Fix and lifecycle actions are not
published and are not served.

The SDS verifier is injected (`authority.VerifyFunc`). The service's `-sds` file
is a **declared** check that compares isotope id, capabilities, rung, and
signature string; a real public-key verifier can replace it without changing the
guard. Do not read "signature" in this revision as cryptographic verification.

Enforcement status: **enforced** in code for the required manifest and claim,
the read-only tool set, rung and capability checks, child narrowing, isotope
matching, composition hashing, transport and nonce checks, slow verification,
the alarm/request/auto rules, the loopback bind, and the 1 MiB cap; **declared**
for a cryptographic isotope signature and for owner discipline not to place a
secret in the manifest, claim, or SDS.

## §16 Other information

Sheet revision 1. Surface source `le.ss/monitor/cmd/resolve-mcp/main.go`; guard
`le.ss/monitor/internal/authority/authority.go`; declared verifier
`le.ss/monitor/internal/sds/sds.go`; bind check
`le.ss/monitor/internal/loopback/loopback.go`; document loaders
`le.ss/monitor/internal/docs/docs.go`; tests
`le.ss/monitor/internal/authority/authority_test.go`,
`le.ss/monitor/internal/sds/sds_test.go`, and
`le.ss/monitor/cmd/resolve-mcp/main_test.go`. Created before serving, per le.ss's
lab-safety contract.

**Declared vs actual:**

| claim | actual |
| --- | --- |
| three read tools | `tools/list` is exactly `resolve.observe`, `resolve.plan`, `resolve.receipt`; an action absent from the manifest is skipped |
| no fix or lifecycle | no `resolve.fix`, `lifecycle.*`, process launch, cluster create, alarm mutation, proxy, upload, or admin tool is served |
| manifest and claim required | the process refuses to start without both; a missing claim is a fail-warning for read and a denial otherwise |
| signed isotope and slow verification | every call requires an isotope; slow verification must be `verified=true`; fast requires an unexpired optimization grant and is still verified |
| alarm before fix | non-read actions require an alarm and an explicit request or named grant; `auto` is denied unless the manifest allows it; no non-read tool is served |
| loopback only | non-loopback `-addr` is refused before listening; stdio is the default |
| no egress or process | no caller field reaches a process, URL, file path, environment, or upstream |
| no state | no file, log, cache, or history is written; the decision is returned, not stored |
| declared signature check | `-sds` is a declared JSON comparison, not a public-key signature |

Findings at this revision: none known between sheet and code. The published
manifest declares only read actions; `resolve.fix` and `lifecycle.launch-adhd`
exist in test fixtures and are deliberately not served. The HTTP transport is
POST-only and stateless, so there is no SSE or session to test. The UI card that
consumes `GET /alarms` is not part of this surface. No separate tracking issue is
opened for these declared limits.
