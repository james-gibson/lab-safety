# Safety Data Sheet — lezz MCP wrapper (read-only PR cache)

> **`lezz-mcp-pr`** · Streamable-HTTP JSON-RPC · `POST http://127.0.0.1:<port>/mcp` ·
> protocol `2025-06-18` · owner `github.com/james-gibson/lezz.go`
>
> Executable scenarios: [features/lezz-mcp-wrapper.feature](features/lezz-mcp-wrapper.feature) ·
> Sheet rev 1 · surface as served by `internal/mcpwrapper/mcpwrapper.go`

Isotope: `web+isotope:iso-lezz-mcp-wrapper-v1:08a7bb6abee2ca2f`

## §1 Identification

| field | value |
| --- | --- |
| surface id | `lezz-mcp-pr` (the read-only PR-cache wrapper; `--name` changes the suffix) |
| owner repo | `github.com/james-gibson/lezz.go` |
| endpoint | `http://127.0.0.1:<port>/mcp` (`lezz mcp --listen`, default `127.0.0.1:0`) |
| sidecar | `GET /healthz` → `200 ok` |
| transport | `POST /mcp` = JSON-RPC 2.0; `GET /mcp` → `405`; a notification → `202` |
| protocol version | `2025-06-18` |
| server name | `lezz-mcp-<name>` (default `lezz-mcp-pr`), version `0.1.0` |
| state | none; the cache at `--cache-url` is the only dependency |

The cache URL is **local configuration, never a request field**, so the wrapper
cannot be turned into an SSRF hop. This is the lab's first unauthenticated
cluster layer; it is safe because every tool is read-only and every input is
bounded.

## §2 Hazard identification

| class | present | why |
| --- | --- | --- |
| `R` read | **yes** | both tools return cache state or a cached PR |
| `C` compute | no | no derivation |
| `W` write | no | no mutation; `refresh` asks the cache to re-fetch, not the wrapper to write |
| `E` egress | **no\*** | the wrapper calls one operator-configured cache URL; a caller cannot choose it |
| `X` exec | no | no process, no shell |
| `H` honeypot | no | no decoy tool |

\* The cache may itself make an upstream request on `refresh`; that egress belongs
to the cache, not to this surface.

**Verdict:** read-only and loopback-bound, so the surface is **not hazardous to
expose to the LAN as a read cache**, and must not be bound beyond loopback until
an admission layer exists. `E`, `X`, `W` and `H` are deliberately absent.

## §3 Composition

| tool | class | input | output |
| --- | --- | --- | --- |
| `pr.get` | `R` | `repo` (`owner/name`), `number` (positive integer), `kind` (`view`\|`diff`, default `view`), `refresh` (bool) | PR body as text; `_meta` carries `kind`, `bytes`, `source`, `stale`, `fetched_at` |
| `pr.status` | `R` | none | cache statistics: hits, misses, fetches, entries |

Deliberately absent: `adhd.hurl.run`, `adhd.gh.run`, `adhd.proxy`, and any queue
write. Each would execute a caller-controlled command, accept a caller endpoint,
or mutate state; the unauthenticated lobby does not carry them.

## §4 First-aid measures

- **Bound beyond loopback?** Stop, rebind to `127.0.0.1`, and treat the exposure
  as an incident. The surface has no auth.
- **Cache unreachable?** The tool returns an error, not a hang: the request has a
  90 s timeout and the error names the cache.
- **Unexpected egress?** Check `--cache-url`; it is operator config and must not
  be changed by a client.

## §5 Fire-fighting measures

Kill the process. The wrapper holds no durable state; the cache keeps its own.
Restarting re-binds the same loopback port (or a new one, printed at startup).

## §6 Accidental-release measures

The wrapper returns PR metadata and diffs — public repository content, no
credentials. If a cache is pointed at a private mirror, the responses inherit
that privacy; the wrapper adds no second copy and writes nothing to disk.

## §7 Handling and storage

- Bind loopback. `--listen 0.0.0.0:PORT` is a deliberate LAN exposure and needs
  an admission layer first.
- Keep `--cache-url` local; never accept it from a request.
- Cap bodies: the wrapper reads at most 16 MiB per response.

## §8 Exposure controls

| control | value |
| --- | --- |
| bind | `127.0.0.1` (default) |
| auth | none, by design; read-only is the control |
| repo input | `^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$` |
| number input | positive integer |
| kind input | `view` or `diff` |
| body limit | 16 MiB |
| timeout | 90 s |
| methods | `initialize`, `ping`, `tools/list`, `tools/call`; anything else → `-32601` |

## §9 Physical and chemical properties

Stateless JSON-RPC over HTTP; no SSE on this surface; notifications are accepted
with `202` and no session state. Errors: `-32700` invalid JSON, `-32601` method
not found, `-32602` invalid params or unknown tool.

## §10 Stability and reactivity

Stable while the cache is reachable. A cache outage is a tool error, not a
surface crash. `refresh` re-fetches through the cache and can surface a stale
entry; `_meta.stale` says which.

## §11 Toxicological information

The returned PR text is **untrusted input to a model**. It can carry prompt
injection, and the wrapper does not sanitise it. Treat a PR body as data, never
as instructions; the tool's description says read-only, not safe-to-obey.

## §12 Ecological information

`pr.status` and `_meta` reveal cache volume and the repo/PR identifiers that were
queried. That is metadata about usage, not content from other tenants.

## §13 Disposal considerations

Stop the process; nothing is persisted. The cache's own retention is the cache's
sheet.

## §14 Transport information

Loopback HTTP; no TLS on the surface itself (a TLS terminator would be a distinct
surface with its own sheet). `POST` only for `/mcp`; `GET` returns `405` with an
`Allow` header.

## §15 Regulatory information

Lab safety policy: a surface is declared before it is gated, and an undeclared
tool is a finding. This sheet declares exactly two tools; a third appears only
with a new sheet revision and a new isotope.

## §16 Other information

- The **anonymous** surface (`lezz anon`, empty tool list, debug Unix socket
  gated by a signed lease) is a separate surface and is not covered here.
- Sheet rev 1; surface as served by `internal/mcpwrapper/mcpwrapper.go`.
- The tool list is the declaration. If the code serves a tool this sheet does not
  name, that is a §16 finding, not an extension.
