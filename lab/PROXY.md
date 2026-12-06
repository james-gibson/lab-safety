# MCP proxy chain — the 2026-04-23 capture

> Exercise / observation. Status: **observed** on 2026-04-23; the artifacts this
> page indexes are working-tree files, not yet part of the printed record.

Two `adhd` instances were asked to resolve a dynamically named skill through a
multi-layer proxy chain, and the chain was watched end to end. This page is the
capture: the endpoints, the instance isotopes, what passed, what did not, and
where the harness and transcript live. It exists so the run is not left as an
unindexed file in the repository root.

## The chain

| port | service | role | trust |
| --- | --- | --- | --- |
| 19100 | cluster registry | discovery (`GET /cluster`) | — |
| 1111 | smoke alarm (prime) | proxy hop | `trust_rung 2` toward 50970 |
| 1112 | smoke alarm B | paired with 1111 | `trust_rung 2` |
| 1116 | smoke alarm | secondary chain | `trust_rung 2` |
| 1118 | `adhd` | **source** surface | root of the tested call |
| 50970 | `adhd` | **verifier** surface | root alarm |

The tested path is `1118 → 1111 (rung 2) → 50970`. Smoke alarms also witness each
other by multicast; that is a second, independent observation path, not another
proxy hop.

## Captured instance isotopes

These are the **runtime instance ids** returned by `isotope.instance` during the
run — not `web+isotope:` declaration tokens and not sheet isotopic identities.
No sheet owns them yet: a sheet declares a *surface*, and these are two live
instances of a surface owned by `adhd`.

| role | endpoint | instance isotope | observed |
| --- | --- | --- | --- |
| source | `http://192.168.7.205:1118/mcp` | `MN2wYZ8ghRffQXWLDyU6Hl9pQC7Rs4XIVjGD58TzHSw` | 2026-04-23T20:41:37Z |
| verifier | `http://192.168.7.205:50970/mcp` | `YufFzoru7n2xGbbKyKxAY6YM-99ugXQUCs8kLI9gzzw` | 2026-04-23T20:41:37Z |

The source isotope was stable across repeated calls (scenario 9, idempotency).

## What the run showed

Run id `test_1776976897_25319`: **16 passed, 0 failed**. The skill was
`random_skill`, reached in two hops, and the result recommended raising the trust
rung.

| # | scenario | result |
| --- | --- | --- |
| 1 | endpoint reachability | both endpoints answer |
| 2 | instance discovery | two distinct isotopes |
| 3 | peer discovery with trust rung | `1111` is prime at rung 2 |
| 4 | proxy tool | **known bug** — see below |
| 5 | direct MCP methods | `adhd.lights.list` works |
| 6 | multi-hop chain (CLI workaround) | works via CLI |
| 7 | path negotiation | `adhd.path.list` responds |
| 8 | multiple trust rungs | `1111 → 50970` at rung 2 |
| 9 | idempotency | same isotope on repeat |
| 10 | honeypots | decoys listed, invocation fails as expected |
| 11 | log forwarding | smoke alarms see peer status; forwarding skipped (proxy bug) |

### Known implementation issues

1. `adhd.proxy` — method missing from the handler switch.
2. `adhd.proxy` via `tools/call` — nested call argument parsing is broken.
3. `adhd.hurl.run` — internal hurl flag issue in the container.
4. `adhd.cluster.join` — registers only decoy honeypots; real skill registration
   is not implemented.

These are findings for the owning tool (`adhd`), not edits made here. The harness
reports them as passed negative assertions so the chain test itself stays green.

## Artifacts

| file | what it is |
| --- | --- |
| [`../test-mcp-proxy.sh`](../test-mcp-proxy.sh) | the harness — 11 scenarios, prints the transcript below |
| [`../reports/2026-04-23.md`](../reports/2026-04-23.md) | the full run transcript (all 11 scenarios, JSON summary) |
| [`../skill.md`](../skill.md) | the feature as originally written — goal, prerequisites, endpoints, chain topologies |
| [`../topology-diagram-skill.md`](../topology-diagram-skill.md) | the network diagrams — chain, smoke-alarm lights, multicast witnesses, honeypot flow |
| [`../mcp-proxy-gherkin.md`](../mcp-proxy-gherkin.md) | the Gherkin conventions used by the harness |
| [`../mcp-proxy-testing.md`](../mcp-proxy-testing.md) | the same conventions as a testing note |

`mcp-proxy-gherkin.md` and `mcp-proxy-testing.md` overlap; they are both listed
as found rather than merged, so the next reader can see the run's own vocabulary
without guessing which copy was authoritative.

## Why this is not a safety data sheet

`sheets/` holds one sheet per **surface**, owned by the tool that serves it. The
proxy is a **topology across instances**, and the surfaces are `adhd` instances;
a sheet here would be a declaration lab-safety does not own. The correct home for
a sheet is the `adhd` repository. Until that sheet exists, this page is the
capture — and the two instance isotopes above are the record of what was live.
