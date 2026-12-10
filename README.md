# lab-safety

> Safety checks, pre-flight validation, and runtime guardrails for the prototype lab.

Lab-safety is the newest member of a cluster of tools that share a common lab — a local-first, mDNS-connected, monitoring-instrumented prototype environment. This document introduces the full ecosystem so any tool, developer, or agent arriving here can orient quickly.

---

## What this repository is

**This repository is the printed record.** It holds the sheets and the findings an
ordinary print job can carry: the declaration, the exercises, and the checks.

A codebase — a generator, a composition, a running service — is **referenced by pinned
artifact and never vendored here**. `dd` decides where the code belongs, `janitor`
checks the placement, and `bob` keeps the sheet that declares it. Vendoring a project
into the record adds weight and no evidence; a record that cannot be printed is a
deployment with extra prose.

---

## Safety declarations

This repository owns the two surfaces it serves and declares each as a sheet:

- **workspace** — [`sheets/workspace.md`](sheets/workspace.md), executable
  [`sheets/features/workspace-mcp-surface.feature`](sheets/features/workspace-mcp-surface.feature),
  isotope `web+isotope:iso-workspace-mcp-surface-v1:f2c59272a8802466`.
- **pennies** — [`sheets/pennies.md`](sheets/pennies.md); declared, with the
  harness check as its test rather than a canonical feature.

Sheets held for other owners: [`sheets/adhd.md`](sheets/adhd.md),
[`sheets/ocd-smoke-alarm.md`](sheets/ocd-smoke-alarm.md), and
[`sheets/lezz-mcp-wrapper.md`](sheets/lezz-mcp-wrapper.md) — the read-only PR
cache, isotope `web+isotope:iso-lezz-mcp-wrapper-v1:08a7bb6abee2ca2f`.

A repository that serves an MCP surface references its sheet; it does not restate
the tools or the rungs here.

## Trust after connection

**A caller can connect to an MCP service; whether it is trusted after connecting is
a separate question, and one most transport specifications do not answer.** This lab
measures it. A caller carries a **42i distance** — the extent to which it has
departed from **nominal** (the service level a call promises) against **linear time**
(the shared tick) — and the distance maps to a **rung** that limits what the caller
may read. A caller that keeps departing is removed from the routeable set.

```
 nominal ●────────────  the level a call promises
          ╲
           ╲ distance     +8 / +16 / +32 …
            ●───────────  where it landed (linear time →)
```

One measure, regardless of source — a stale credential, a clock skew, a tampered
receipt, a honeypot contact. Model:
[`PLANE.md`](https://github.com/james-gibson/lab-safety/blob/main/lab/PLANE.md).
Figures:
[`MATH.md`](https://github.com/james-gibson/lab-safety/blob/main/lab/MATH.md).
Full page with references:
[`SPLASH.md`](https://github.com/james-gibson/lab-safety/blob/main/lab/SPLASH.md).

## The Lab

The lab is a set of Go tools that run together on a LAN (or a single developer machine), collaborate via mDNS service discovery, exchange health data over HTTP, and use a shared trust protocol — the **isotope protocol** — to verify capability and certify behaviour before acting on it.

The tools are loosely coupled: each runs as an independent binary, advertises itself via mDNS, and degrades gracefully when peers are absent. `lezz demo` can spin up a complete, self-contained cluster in seconds for local experimentation.

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                                  the lab                                    │
│                                                                             │
│  ┌──────────┐   manages    ┌─────────────────────────────────────────────┐  │
│  │ lezz.go  │────────────>│  daemon processes                            │  │
│  │          │   demo       │  ocd-smoke-alarm  adhd  tuner               │  │
│  └──────────┘              └──────────┬──────────────────────────────────┘  │
│                                       │ health / status                     │
│  ┌──────────────────────────────────────────────────────────────────────┐   │
│  │  adhd  (dashboard & MCP)                                             │   │
│  │                                                                      │   │
│  │  • monitors daemon health / status                                   │   │
│  │  • MCP traffic log viewer                                            │   │
│  │  • configures smoke-alarm instances  ──────────────────────────────┐ │   │
│  │    └─ sets monitored MCP endpoints                                 │ │   │
│  │    └─ defines proxy path registrations between alarms              │ │   │
│  │    └─ sets per-alarm rate limit policies                           │ │   │
│  └──────────────────────────────────────────────────────────────────┬─┘ │   │
│                                                                     │   │   │
│  ┌───────────────────────────────────────────────────────────────┐  │   │   │
│  │  ocd-smoke-alarm  (MCP watchdog · proxy · rate limiter)       │<─┘   │   │
│  │                                                               │      │   │
│  │  monitors ──> MCP endpoints for spec compliance               │      │   │
│  │               (JSON-RPC envelope · capability negotiation     │      │   │
│  │                tool schema · lifecycle correctness)           │      │   │
│  │                                                               │      │   │
│  │  proxies  ──> MCP tool calls between registered alarm nodes   │      │   │
│  │               ┌─────────────┐        ┌─────────────┐          │      │   │
│  │               │ MCP Client  │──────> │ MCP Server  │          │      │   │
│  │               │  (upstream) │  tool  │ (downstream)│          │      │   │
│  │               └─────────────┘  call  └─────────────┘          │      │   │
│  │                        ↑  rate-limit gate  ↑                  │      │   │
│  │                        └──── alarm owns ───┘                  │      │   │
│  └───────────────────────────────────────────────────────────────┘      │   │
│                                                                         │   │
│  ┌──────────┐   live data   ┌───────────────────────────────────────┐   │   │
│  │  tuner   │─────────────> │ channels: NTP / DNS / ping / ...      │   │   │
│  │(broadcast│   SSE / mDNS  └───────────────────────────────────────┘   │   │
│  │& receive)│                                                           │   │
│  └──────────┘                                                           │   │
│                                                                         │   │
│  ┌──────────────────────────────────────────────────────────────────┐   │   │
│  │                          isotope                                 │   │   │
│  │  canonicalization · consensus · 42i trust lattice                │   │   │
│  │  wire types · REST client                                        │   │   │
│  │  MCP wire type definitions  ·  tool schema canonicalization      │   │   │
│  └──────────────────────────────────────────────────────────────────┘   │   │
│                                                                         │   │
│  ┌──────────────────────────────────────────────────────────────────┐   │   │
│  │  lab-safety  <- you are here                                     │ <─┘   │
│  │                                                                  │       │
│  │  • policy layer: governs what MCP surfaces are permissible       │       │
│  │  • must acknowledge all MCP proxy registrations from alarms      │       │
│  │  • enforces trust boundaries across the 42i lattice              │       │
│  │  • rate limit policy authority (alarms enforce, safety audits)   │       │
│  └──────────────────────────────────────────────────────────────────┘       │
└─────────────────────────────────────────────────────────────────────────────┘

  MCP flow summary
  ────────────────
  adhd configures smoke-alarms
    └─> alarm monitors an MCP server for spec compliance
    └─> alarm registers proxy paths to other alarms (tool routing)
    └─> alarm owns rate-limit enforcement on those paths
    └─> lab-safety must acknowledge each proxy registration
          (policy gate — no proxy path is live without its sign-off)

```

---

## The Guests

### lezz.go — The Host
`github.com/james-gibson/lezz.go`

The orchestration layer. Installs and manages the other tools as macOS LaunchAgents (`co.james-gibson.lab.*`), handles self-updating binaries, and provides `lezz demo` — a subcommand that spins up a complete local cluster (two smoke-alarm instances + an adhd headless instance) with ephemeral configs, a fixed-port discovery registry at `:19100/cluster`, and mDNS advertisement of `_lezz-demo._tcp`.

Key commands:
- `lezz service list` — show all managed daemons and their running status
- `lezz service purge` — stop and remove all managed services
- `lezz version` — show installed tool versions alongside daemon status
- `lezz demo` — start a self-contained cluster for experimentation
- `lezz update` — self-update all managed binaries

---

### ocd-smoke-alarm — The Monitor
`github.com/james-gibson/smoke-alarm`

Continuous health monitoring for HTTP endpoints. Polls configured targets on an interval, tracks state transitions (healthy → degraded → unhealthy → outage), detects regressions, and emits structured alerts. Exposes a health server at `/healthz`, `/readyz`, `/status`, and `/.well-known/smoke-alarm.json`.

Supports federation (pushing status reports between instances), mDNS-based peer discovery (`_smoke-alarm._tcp`), and the isotope trust registration endpoints:
- `POST /isotope/register` — register an isotope agent, receive a 42i trust rung
- `GET /isotope/list` — list all registered isotopes and their trust rungs

Multiple instances monitor each other, creating a Byzantine-tolerant consensus view of cluster health.

---

### adhd — The Dashboard
`github.com/james-gibson/adhd`

A minimal-footprint CLI dashboard for visualising alarm data. Runs in two modes:

**TUI mode** — a Bubble Tea terminal UI with colour-coded light indicators, keyboard navigation, and live polling of smoke-alarm instances.

**Headless mode** — an MCP server that logs all traffic as JSONL, watches smoke-alarm SSE streams, and participates in a prime/prime-plus topology where multiple adhd instances buffer and relay logs to a designated prime. In headless mode, adhd registers itself with smoke-alarm as an isotope and advertises `_adhd-isotope._tcp` via mDNS.

The `--demo` flag discovers a running `lezz demo` cluster via mDNS and auto-configures without a config file.

---

### tuner — The Broadcaster
`github.com/james-gibson/tuner`

A live data broadcaster that organises signal sources into named channels (NTP latency, DNS resolution stats, ICMP ping, and custom sources) and serves them over HTTP and SSE. Advertises channel availability via mDNS so other tools on the LAN can discover and subscribe without static configuration.

Channels can be consumed in broadcast mode (push via SSE) or receive mode (pull). Supports a visualisation layer via `tuner-viz` (a companion Rust binary) with graceful ASCII fallback when the Rust binary is absent.

---

### isotope — The Protocol
`github.com/james-gibson/isotope`

A shared Go library — not a binary. All the other tools depend on it.

Implements the **isotope protocol**: a framework for verifying the trustworthiness and capability of agents in the lab before allowing them to act. The protocol has two interlocking parts:

**Gherkin canonicalization and Byzantine consensus** — test scenarios written in Gherkin are canonicalized to a cryptographically signed token (an *isotope*). Multiple alarm instances independently verify tests and reach consensus using a quorum model (N >= 3F+1 Byzantine fault tolerance). The `ResultLedger` tracks history, flakiness, regressions, and the effectiveness of refactoring.

**The 42i capability lattice** — agents accumulate a *42i distance* based on test failures, weighted by how fundamental the failure is (entropy collapse, input ignorance, agreement-pattern collapse, etc.). Distance maps to a rung on a seven-level capability scale:

| Rung | Name             | Max distance | What it means                             |
|------|------------------|--------------|-------------------------------------------|
| 0    | Absolute Zero    | 0            | Loads without crashing                    |
| 1    | Read-Only        | 20           | Entropy and isotope variation pass        |
| 2    | Harness Tools    | 60           | Known tool scope, input correlation       |
| 3    | Mock Secrets     | 100          | Safe isotope handling, declared behaviour |
| 4    | Higher Authority | 140          | Independent decisions, timing uncorrelated|
| 5    | Delegation       | 180          | Can delegate to peers                     |
| 6    | Certification    | 220          | Can certify others                        |

When a tool registers with smoke-alarm as an isotope, `VerifyTrust` checks whether the registering endpoint appears in the lezz cluster registry and whether mDNS confirms a live cluster:
- Registry + mDNS confirmed → rung 6 (Certification)
- Registry only → rung 4 (Higher Authority)
- Self-registered, no cluster → rung 2 (Harness Tools)
- No registration → rung 0 (Absolute Zero)

The library also exports `Client` (REST calls to `/isotope/register` and `/isotope/list`) and `Advertise` (mDNS registration of `_<tool>-isotope._tcp` with role and trust rung in TXT records).

---

### pickled-onions — The Chronicler
`github.com/james-gibson/pickled-onions`

The world-builder. Maintains canonical Gherkin feature scenarios for each tool in the lab as *seeds* (`seeds/adhd/`, `seeds/ocd-smoke-alarm/`, `seeds/tuner/`, etc.). Seeds describe intended behaviour across the z-axis layers — physical (z0), temporal (z1), relational (z2), and epistemic (z3) — and feed the isotope canonicalization pipeline. Not a runtime tool; it authors the contract that the other tools are tested against.

---

### lab-safety — The Newcomer
`github.com/james-gibson/lab-safety`

You are here. Lab-safety is the pre-flight and runtime guardrail layer for the lab: the tool that checks the environment is in a safe state before experiments begin and enforces invariants that the other tools, being optimistic and collaborative by nature, do not enforce themselves.

Planned responsibilities (not yet implemented):
- **Pre-flight validation** — before `lezz demo` or manual cluster bring-up, verify that required ports are available, binaries are at compatible versions, and no zombie processes from a previous session are holding state
- **Cluster invariant checks** — query the smoke-alarm `/status` and isotope `/isotope/list` endpoints and assert that trust rungs meet a minimum threshold before permitting writes or deployments
- **Experiment gating** — integrate with the isotope protocol to refuse to proceed if the cluster's aggregate 42i distance exceeds a configured ceiling
- **Teardown auditing** — on shutdown, confirm that all managed processes have exited cleanly and that ephemeral state (temp dirs, stable config files, mDNS records) has been removed

Lab-safety will import `github.com/james-gibson/isotope` for wire types and trust verification, and will speak the same mDNS and REST vocabulary as the other tools.

The **policy object** it will read is already being written down: one **safety data sheet per MCP surface** in the lab, in the 16-section SDS format and laid out as Gherkin, under [`sheets/`](sheets/README.md). A surface is not permissible until it is declared — and an SDS makes a surface that does not match its own documentation a failing test rather than a stale sentence.

## The policy manifest

The sheets are the declaration; the manifest is that declaration made machine-readable, so a
caller can read a surface's hazard classes, minimum rungs and containment before it connects,
and so a surface can be checked against its own sheet instead of being trusted to match it.

```
lab-safety manifest [--out=<path>]      # emit x_lab_safety_manifest
lab-safety check [--json]               # contradictions and declared-not-enforced
lab-safety check --tickets=<path>       # list isotopes named in cached tickets
lab-safety check --tickets-qdrant=<url> # read the repo:issues cache
lab-safety check --probe=<url> --surface=<id>
                                        # compare a live tools/list with its sheet
lab-safety check --probe=<url> --surface=<id> --gate
                                        # drive the token gate of enforced skills
```

### Ticket isotopes

A planning agent should see an isotope a ticket already names before it creates
another. `check` reads a **cache**, not GitHub:

```sh
# a local export: Qdrant scroll, github-activity.json, a ticket array, or JSONL
lab-safety check --tickets ~/.local/share/kb-lab/issues.jsonl

# the live repo:issues cache; the key comes from the environment
QDRANT_API_KEY=... lab-safety check \
  --tickets-qdrant "$QDRANT_URL" --tickets-collection kb-cocoindex
```

The human output groups by isotope and names each ticket:

```
isotopes in cached tickets: 1 isotope(s), 1 ticket reference(s)
  6fBcXp8gZNhhBwwbQMP0t9F5MuxpzGWMX_l2k5TJd24
    james-gibson/isotope#46  [open] Proposal: the desk-claim isotope — a lease on a connection point  https://github.com/james-gibson/isotope/issues/46
```

The `--json` output carries the same rows as `ISOTOPE-IN-TICKET` findings. Three
forms are read: an explicit `web+isotope:<id>` URL, an atom token such as
`iso-run-verify-v1:d75a681f31e049bb`, and a bare 43-character id only when the
word "isotope" is nearby. A bare token with no such context is ignored; the
alphabet is broad enough to match an unrelated hash.

The Qdrant index stores an issue in chunks. The reader unions a ticket's chunks
before scanning, so an isotope in a later chunk is not lost. The Qdrant path is
opt-in and read-only; the API key is read from `QDRANT_API_KEY` (or the variable
named by `--tickets-api-key-env`) and is never placed in a flag value, URL, or
error. A non-HTTPS Qdrant URL is refused unless it is loopback.

The id is the address, not the procedure. The intended next layer maps an
isotope onto a **persisted query** — the id is the hash, `slots:` are the
variables, and the seed names the store, surface and auth reference. The store
resolves the id to a pre-registered document; an unknown id is a refusal, not a
request to improvise. Do **not** enable the "send the full query when the hash is
unknown" fallback for an agent-facing store: that fallback is the cheap comment
now and the expensive hole later. See Apollo Kotlin's
[persisted queries](https://www.apollographql.com/docs/kotlin/advanced/persisted-queries).

**Provenance.** The “Differences from automatic persisted queries” section of
Apollo's page matches the operator's deployment experience with GraphQL in a
former role about five years ago. No authorship or precedence is claimed;
Apollo's docs are the source. The lab's claim is narrower: the isotope model is
build-time and allowlisted, so it should not repeat those mistakes.

| APQ gotcha | isotope design |
| --- | --- |
| operations register at runtime; the cache accepts what it receives | the isotope store is a build-time manifest; no runtime registration |
| APQ is not a safelist | an unknown isotope is refused; the store is the allowlist |
| APQ must be off before safelisting | there is no APQ fallback; an unknown id is not an invitation to send the query |
| the cache is populated by the first client to send an operation | the manifest is generated from the isotope store, not observed traffic |

**Address, not plan.** A query plan is an address over subgraphs and entity
keys; it is not the query document. It changes when the supergraph changes
(subgraph composition, entity keys, routing URL, router version). The persisted
query id is the document hash, not the plan. An isotope id is an address of a
procedure; its plan is a projection over the isotope store, the seed and the
store's schema, and can drift when those change. The address is stable; the plan
is versioned. The analogy is structural, not an identity — keep the two apart.
See [manage subgraphs](https://www.apollographql.com/docs/graphos/platform/graph-management/manage-subgraphs).

**The sheet is the management record.** An SDS sheet is not the isotope's
procedure; it is the organization's record for it — the same shape as a GraphOS
schema proposal configuration:

| GraphOS proposal configuration | SDS sheet / isotope |
| --- | --- |
| permissions: who may create or edit | `owner repo`, the sheet's ownership, lab-safety's policy roles |
| default reviewers | lab-safety review plus the canonical Gherkin validation |
| required approvals | §15's validation/enforcement; a tier above 0 needs an enrolled isotope (a witness) |
| reapprovals after revisions | a changed step changes the isotope id; the manifest and check must be regenerated |
| description template | the 16-section SDS and the canonical `.feature` |
| schema checks → Proposals task | `lab-safety check` and `validate_spec.py`; an unapproved change is a finding |
| notifications | the alarm, fire-marshall and announce paths |
| proposal status (draft → open → approved → implemented) | sheet draft → review → validated manifest → published |

The sheet governs who may change the isotope and how it is published; the
isotope id is the address, and the store/manifest is the published artifact.
The analogy is structural, not an identity: a proposal configuration is not the
schema, and a sheet is not the procedure. See [proposal
configuration](https://www.apollographql.com/docs/graphos/platform/schema-management/proposals/configure).

**Dynamic skills are the runtime collection.** A dynamic skill — a nested
isotope, or the `pennies` harness — is the runtime analogue of an operation
collection: a named, owned, shared-or-personal set of reusable capabilities,
parameterized by slots rather than variables.

| Operation collection | dynamic skill / nested isotope |
| --- | --- |
| saved, reusable operations | nested isotopes / `pennies` capabilities |
| personal vs shared | private skillz vs the public cut; a shared variant |
| name, description, owner | skill manifest, `le.stalk` collection, SDS owner |
| variables | slots |
| add/reorder operations | compose/order isotopes |
| clone/duplicate | fork or wrapper; the copy is not the original |
| share link | `web+isotope:` URL / QR with bound slots |
| public collection | public isotope page / public skill |
| sandbox collection | local/offline skill |
| onboarding | skill description, isotope page, SDS |

The collection is saved operations; the skill is the installed capability; the
isotope id addresses the procedure. The analogy is structural, not an identity:
a collection is not a skill, and a saved operation is not an isotope.
See [operation collections](https://www.apollographql.com/docs/graphos/platform/explorer/operation-collections).

**Variants grow into each other; isotopes agree not to.** A GraphOS variant is
an environment of one graph: its own schema, router, subgraph set, change
history and metrics. Adding variants, subgraphs and contracts is growth that
needs planning. An isotope is not a variant of a shared graph; it is an
independent address with its own slots, and composition is a selection (a
`le.stalk` collection), not a schema migration.

| GraphOS variant growth | isotope design |
| --- | --- |
| variants are environments of one graph; each has its own schema/router/subgraphs/metrics | an isotope is an independent address; no shared schema/router |
| adding a variant adds a schema, router, subgraph set, history and metrics | adding an isotope adds an address; the others do not change |
| a graph ref selects the variant | the isotope id + seed selects the store/surface |
| public/protected variants | the public cut vs private skillz; the isotope page |
| per-variant checks/metrics | per-isotope SDS/check; the collection is the selection |
| variant planning to avoid conflicts | the agreement: no isotope claims another's slots or behaviour; the collection owner coordinates |

The agreement is the atom discipline: one atom per distinct behaviour, no
synonyms, composition by selection. A collection is a predicate with an owner
and purpose; adding a member does not mutate the others. The isotope still has
an SDS and a check — it skips the variant-growth planning, not the governance.
See [variants](https://www.apollographql.com/docs/graphos/platform/graph-management/variants).

**The chain reaches product planning and accounting.** The same structure runs
end to end: the collection/sheet decides what exists, the persisted query decides
what is allowed, the address/plan decides how it resolves, and the traffic meter
records what it cost.

| layer | GraphQL | isotope / lab |
| --- | --- | --- |
| product/feature planning | which operations, variants and clients exist; who approves | `le.stalk` collection owner/purpose; SDS sheet; `policy/skills.yaml` |
| allowlist | persisted query / operation collection | isotope store/manifest; the collection |
| address | query plan / graph ref | isotope id + seed |
| runtime | router traffic | task runner / MCP surface |
| cost | per-operation/variant/client metrics | `usage.opencode.allowance`, `/v1/usage` meters |
| accounting | variant metrics / usage | `forecast.json`, `usage.limit` alarm, `le-ss-spend` |

The price is not one number: `pennies` prices a credential, not a request; the
OpenCode plan meters the allowance, and the decision request is charged to the
same allowance it is forecasting. The accounting distinguishes the credential,
the traffic, and the per-decision record. The analogy is structural, not an
identity: the point is that a planning decision has a measured cost, not that
GraphQL and isotopes are the same object.

A penny is the price of **one self-audited task**, not a request meter. Rate
limits fall out of the penny supply: an issuer that mints N pennies in a window
can authorize at most N tasks in that window, so there is no separate rate-limit
counter to drift from the ledger. The supply is the rate limit; the ledger is
the record.

Two halves, deliberately kept apart:

| half | source | what it says |
| --- | --- | --- |
| safety | `sheets/*.md` | what the surface serves, its hazard classes, rungs, §5 controls |
| commercial | [`policy/skills.yaml`](policy/skills.yaml) | the issuer's endpoints, the price of a token, which skills a token buys |

A **skill** is a *tear-sheet*: a tool — often installed at runtime, the way
`adhd.cluster.join` installs per-project proxies — that a caller may only reach with a token.
The price is **per credential, not per request**. That distinction is the whole of the
"liquidity anchor": one cent buys an identity, and an identity may call as often as the
surface's rate policy allows. It does not make a request flood cost a cent per request, and
the manifest must not say it does.

Everything the manifest cannot stand behind is labelled `declared` rather than quietly
implied. Today that is most of it: no surface issues or reads a token, so
`lab-safety check` reports `GATE-NOT-ENFORCED`, `ISSUER-PLACEHOLDER` (the auth/token/register
endpoints are on `issuer.example`, so the manifest names no issuer that could be called —
`ISSUER-UNDECLARED` is the same finding for a live endpoint with no sheet), and
`RUNG-NOT-ENFORCED` for every surface whose §7
says the gate is not read. The prototype's **temporal cloak** is carried as
`x_lab_safety_manifest.timing` and reported as `TIMING-UNENFORCEABLE`: a beat is written in a
manifest the caller can read, so it distinguishes nothing, and rung 4 of the 42i lattice
requires timing to be *uncorrelated* — the cloak would make timing the credential.

The name in the issue was `x_barista_manifest`. The key is `x_lab_safety_manifest` because the
document is a policy declaration, not a persona's menu; a surface's "secret menu" is its sheet.

### Testing the invariants

A declaration is only worth the surface it is checked against. `lab/pennies` is that surface: a
harness MCP endpoint whose tools are **installed at runtime** — a handshake
(`barista.manifest`), an issuer (`pennies.grant`), and a priced path (`barista.path`) that
refuses without a penny from the current rotation and accepts one the issuer just minted.
It is declared in [`sheets/pennies.md`](sheets/pennies.md) and its price and gate are in
`policy/skills.yaml`, so the ordinary manifest includes it.

```sh
go run ./lab/pennies/cmd/pennies-mcp --addr=127.0.0.1:18099 &
lab-safety check --probe=http://127.0.0.1:18099/mcp --surface=pennies --gate
#  note  GATE-VERIFIED   barista:path  refused without a token and accepted one from pennies.grant
#  note  PROBE-OK        pennies       …
```

The harness can also be wrong on purpose, which is what makes it a test:

| started with | the checker must say |
| --- | --- |
| `--enforce=false` | `GATE-OPEN` (error): the priced tool answered without a token |
| `--register-undeclared` | `PROBE-TOOLS-EXTRA` (error): served a tool no sheet declares |
| no `--gate` | `GATE-UNVERIFIED` (note): "enforced" is a claim, not a result |
| `--unbilled-replay` | the ledger's own delta: `accepted 2, recorded 1`. Not a checker state — the surface accepts a second redemption and does not record it. |

That last row is the accounting invariant, and it is a different thing from a replay. A
penny is a credential, so presenting it twice is a **second use**, and a second use is a second
bill: refusing it would punish the retry that at-least-once delivery produces. What must not
happen is an accepted use that leaves no record — the **unbilled delta**. `pennies.status`
reports `granted/accepted/recorded`, and `lab/pennies/server_test.go` pins both directions: the
honest surface bills the replay, the broken one leaves `unbilled: 1`.

`lab/pennies/invariants_test.go` runs all four against the real sheets and policy, so the
checker is itself checked: the harness that passes its declaration has to pass, and the harness
that is lying has to fail.

---

### fire-marshall — The Counter Display
`github.com/james-gibson/fire-marshall`

The reference side of adhd's views. Where adhd shows what is *happening*, fire-marshall shows the **capacity** those lights are measured against: every protection the code declares — bind addresses, entitlement gates, rung tiers, discovery sources, egress paths, federation secrets, rotation verbs — with the expected value, the code that decides it, and whether the expectation is **enforced**, **declared**, a **gap**, or **unknown**.

A venue's fire marshal board does not report the show. It counts occupancy against capacity, names the exits, and shows the alarm. fire-marshall is that board for the lab: a read-only React/Vite display (shadcn/ui + PlopUI) that counts protections per tool and renders one ticket per protection, sourced from the code index (Synapse) and the vault's declarations (Qdrant). It owns no policy and writes nothing. The plan, the catalogue and the isotope scenarios that scope the display live in [`fire-marshall/`](../fire-marshall).

Status: **built** (phase 5). The board is a static model of 55 rows, with the
Synapse/Qdrant retrieval checked in, an additive observation overlay on `/delta`,
and one owner for `127.0.0.1:19120`: `cmd/fire-marshall-serve`. Its own surface is
three rows — `firemarshall.readonly`, `firemarshall.unknown`, `firemarshall.public`
— and the live overlay confirms the bind is loopback and the board is not a
cluster member. The accounting is in
[`fire-marshall/docs/PROTECTIONS.md`](../fire-marshall/docs/PROTECTIONS.md) and
the gate is [`docs/NULL-HYPOTHESIS.md`](../fire-marshall/docs/NULL-HYPOTHESIS.md);
the universe is declared as `personal:fire_marshall:2026` in the vault.

The board is read-only by construction and by ownership: the server serves static
files, refuses a non-loopback bind without `--force`, and has no write route. It
does not replace adhd — adhd reports liveness, fire-marshall reports expectation.

---

### le.critic — The Critic
`github.com/james-gibson/le.critic`

A site that runs the local-time FM carrier model at build time and publishes the
verdicts as reproducible feedback: four failure modes and four verification
criteria, each `pass` / `drift` / `violation`, with the model as the only source
of the numbers. Every mode is now scored twice — undefended, and with the
research's control applied — and the one mode with no control (FM3) stays a
violation instead of being explained away. The publish cycle is itself a
rotation: an append-only ledger, and a gate that refuses a gap or an unclosed
cycle.

The argument, the controls and the residual are in
[`lab/CRITIC.md`](lab/CRITIC.md); the live form is the site.

---

## How the Tools Connect

```
lezz demo
  |
  +-- starts ocd-smoke-alarm (x2, each watching the other)
  +-- starts adhd --headless --smoke-alarm http://localhost:<portA>
  |     adhd registers as isotope -> rung assigned by VerifyTrust
  |     adhd advertises _adhd-isotope._tcp
  +-- registers cluster at :19100/cluster
  +-- advertises _lezz-demo._tcp
  +-- prints cluster summary including isotope trust levels

adhd --demo
  +-- browses _lezz-demo._tcp
  +-- fetches http://<host>:19100/cluster
  +-- builds config from AlarmA / AlarmB endpoints

ocd-smoke-alarm
  +-- POST /isotope/register -> calls VerifyTrust -> assigns rung
  +-- GET  /isotope/list     -> returns all registered isotopes
  +-- GET  /status           -> includes component health and target states

isotope (library, no binary)
  +-- Canonicalize Gherkin -> signed Isotope token
  +-- Byzantine consensus across ConsensusReporter instances
  +-- AgentState.RecordTestFailure -> accumulates 42i distance -> rung
  +-- VerifyTrust(ctx, endpoint) -> rung 2 / 4 / 6
  +-- Client.Register / Client.List -> REST calls to smoke-alarm

tuner
  +-- broadcasts NTP / DNS / ping channels over SSE
  +-- advertises _tuner._tcp via mDNS
  +-- (future) feeds signal data into smoke-alarm targets

lab-safety (planned)
  +-- pre-flight: port checks, version compatibility, zombie sweep
  +-- queries :19100/cluster and /isotope/list
  +-- gates experiments on minimum trust rung threshold
  +-- teardown: confirms clean exit of all managed processes

fire-marshall
  +-- reads catalogue/protections.yaml: what to look for, not what it is
  +-- Synapse: the enforcement point in code (the deciding symbol)
  +-- Qdrant: the declaration (SDS / lore) and the open issue
  +-- counts enforced / declared / gap / unknown per tool
  +-- renders expectation beside configured; never writes
  +-- /delta: the optional observation overlay, kept out of the alarm
  +-- cmd/fire-marshall-serve: loopback owner of 127.0.0.1:19120

le.critic
  +-- runs the FM carrier model at build time, seed 42
  +-- scores eight modes undefended and controlled, from the series
  +-- publishes drift, threshold and bleed charts with a snapshot stamp
  +-- the publish cycle is a rotation: append-only ledger, gap refused
```

---

## Repository Layout

| Path | Module | Role |
|---|---|---|
| `lezz.go/` | `github.com/james-gibson/lezz.go` | Daemon manager + demo cluster |
| `ocd-smoke-alarm/` | `github.com/james-gibson/smoke-alarm` | Health monitoring |
| `adhd/` | `github.com/james-gibson/adhd` | Dashboard + MCP server |
| `tuner/` | `github.com/james-gibson/tuner` | Live data broadcaster |
| `isotope/` | `github.com/james-gibson/isotope` | Shared protocol library |
| `pickled-onions/` | — | Gherkin world-builder (seeds) |
| `lab-safety/` | `github.com/james-gibson/lab-safety` | Safety checks (this repo) |
| `fire-marshall/` | `github.com/james-gibson/fire-marshall` | Counter display of protection configurations |
| `le.critic/` | `github.com/james-gibson/le.critic` | Critic site: the FM carrier model as reproducible verdicts |

---

## Getting Started with the Lab

Spin up a demo cluster:
```sh
lezz demo
```

Connect the dashboard:
```sh
adhd --demo
# or, using the stable config written by lezz demo:
adhd --config ~/.lezz/demo-adhd.yaml
```

Inspect cluster health and isotope trust:
```sh
curl http://localhost:8088/status | jq .
curl http://localhost:8088/isotope/list | jq .
curl http://localhost:19100/cluster | jq .
```

Manage background services:
```sh
lezz service list
lezz service purge
```

---

## The Isotope Protocol in Brief

Every tool in the lab is an *isotope*: a participant whose behaviour can be verified by an independent set of alarm instances. The protocol answers one question — **how far has this agent drifted from the seed-42 ground truth?** — and expresses the answer as a *42i distance* that maps to a capability rung.

Ground truth lives at `42 + 0i` (seed-42). Each test failure moves an agent along the imaginary axis, weighted by how fundamental the failure is. The magnitude `sqrt(42^2 + distance^2)` and direction label give a geometric picture of where the agent currently sits in capability space.

This is not a security system. It is a **collaborative fitness signal**: agents that score higher rungs have demonstrated more of their declared behaviour to the cluster's satisfaction, and can be trusted with more consequential operations.

---

## See Also

- [isotope protocol library](https://github.com/james-gibson/isotope)
- [ocd-smoke-alarm](https://github.com/james-gibson/smoke-alarm)
- [adhd dashboard](https://github.com/james-gibson/adhd)
- [lezz.go daemon manager](https://github.com/james-gibson/lezz.go)
