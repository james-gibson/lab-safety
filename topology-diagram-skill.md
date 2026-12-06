# Skill: Connection Topology Diagram

## Overview

This skill diagrams the MCP proxy chain, smoke alarms, and honeypot network.

## Topology Diagram

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                        LAB-SAFETY NETWORK TOPOLOGY                          │
│                              (2026-04-23)                                │
└─────────────────────────────────────────────────────────────────────────────┘

                              ┌─────────────────┐
                              │  :19100         │
                              │  Cluster        │
                              │  Registry       │
                              │  (GET /cluster) │
                              └────────┬────────┘
                                       │
            ┌──────────────────────────┼──────────────────────────┐
            │                          │                          │
            ▼                          ▼                          ▼
    ┌───────────────┐         ┌───────────────┐         ┌───────────────┐
    │ demo-44741    │         │ demo-45657    │         │ demo-599     │
    │ adhd_mcp:    │         │ adhd_mcp:    │         │ adhd_mcp:    │
    │ 65363/mcp    │         │ 50970/mcp    │         │ 49189/mcp    │
    └───────────────┘         └───────────────┘         └───────────────┘
            │                          │                          │
            ▼                          ▼                          ▼
    ┌───────────────┐         ┌───────────────┐         ┌───────────────┐
    │ Smoke A      │         │ Smoke A      │         │ Smoke A      │
    │ :65361      │         │ :50968      │         │ :49186      │
    └───────────────┘         └───────────────┘         └───────────────┘

┌─────────────────────────────────────────────────────────────────────────────┐
│                         ACTIVE CHAIN (TESTED)                              │
└─────────────────────────────────────────────────────────────────────────────┘

                    ┌──────────────┐
                    │   1118      │  SOURCE
                    │   adhd      │  MCP ENDPOINT
                    └──────┬──────┘
                           │
                           │ trust_rung = 2
                           ▼
                    ┌──────────────┐
                    │   1111      │  PRIME SMOKE
                    │   alarm     │  (trust_rung 2)
                    └──────┬──────┘
                           │
      ┌────────────────────┼────────────────────┐
      │                    │                    │
      ▼                    ▼                    ▼
┌───────────┐      ┌───────────┐      ┌───────────┐
│   1112    │      │   1116    │      │  50970   │
│  smoke B  │      │  smoke    │      │ verif-  │
│ (rung 2) │      │ (rung 2) │      │  i er  │
└───────────┘      └───────────┘      └───────────┘

Legend:
  trust_rung 2 = Verified proxy capable
  Smoke A/B = Paired smoke alarms
```

## Connection Details

### Endpoints

| Port | Service | Role | Chain | Trust Rung |
|------|---------|------|------|-----------|
| 19100 | Registry | Cluster discovery | N/A | N/A |
| 1111 | Smoke A | Prime alarm | 1118→1111→50970 | 2 |
| 1112 | Smoke B | Paired with 1111 | 1118→1111→50970 | 2 |
| 1116 | Smoke | Secondary chain | 1118→1111→50970 | 2 |
| 1118 | adhd | Source MCP | 1118 is root | N/A |
| 50970 | adhd | Verifier MCP | Root alarm | N/A |

### HTTP Paths

| Endpoint | Method | Purpose |
|----------|--------|---------|
| :19100/cluster | GET | List registered clusters |
| :1118/mcp | POST | MCP JSON-RPC |
| :1111/mcp | POST | Smoke alarm MCP |
| :50970/mcp | POST | Verifier MCP |

## Smoke Alarm Lights

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                           SMOKE ALARM LIGHTS                                │
│                    (FSM - Finite State Machine)                              │
└─────────────────────────────────────────────────────────────────────────────┘

States: GREEN → [transition] → RED → [recovery] → GREEN
        ↑_______________________________________|

Each light is a STATE, not a permanent status!

┌──────────────────────────────────┐
│ LIGHT           │ STATUS │ DETAILS  │
├──────────────────────────────────┤
│ dashboard-health│ green  │ OK     │
│ light-status   │ green  │ OK     │
│ mcp-compliance│ green  │ OK     │
│ smoke:SA-A/peer│ RED    │ 404    │  ←── Peer unreachable (recoverable)
│ smoke:SA-B/peer│ RED    │ 404    │
└──────────────────────────────────┘

State Transitions:
  GREEN ─(peer unreachable)──› RED ─(peer recovery)──› GREEN
     ↑____________________________________________|

Key: GREEN = peer wants subscription, RED = failure propagates

Why RED propagates but GREEN doesn't:
  - RED: Failure recorded for multipath Byzantine consensus
  - GREEN: Peer subscribes itself (not automatic)
  - Certification process decides if agents handled properly
```

## Multicast Witness Pattern

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                   MULTICAST vs MCP PROXY                                  │
└─────────────────────────────────────────────────────────────────────────────┘

MCP PROXY (trust_rung chain):
  1118 → 1111 (rung 2) → 50970
  - Chain-based, sequential hops
  - Each hop validates identity

SMOKE ALARM (multicast):
  - Each host broadcasts to ALL configured peers
  - Not chain-based
  - Multiple witnesses see same event
  - Byzantine consensus via independent witnesses

Example: Peer 50968 goes down
  - 50970's alarm-a (peer) → RED
  - 1111 also saw alarm-a RED (if configured)
  - Multiple witnesses = Byzantine consensus
  - Certification decides handling adequacy
```

## Honeypot Flow

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                      HONEYPOT DETECTION FLOW                           │
└─────────────────────────────────────────────────────────────────────────────┘

  1. Register honeypot (decoy)
     │
     ▼
  2. Appears in tools/list
     │
     ▼
  3. Trouble maker calls decoy tool
     │
     ▼
  4. Tool invocation FAILS (expected)
     │
     ▼
  5. Smoke alarm detects disturbance
     │
     ▼
  6. Peer light may change (tuning pending)
     │
     ▼
  7. Logs forwarded internally
     │
     ▼
  8. Root alarm (50970) sees propagation

Command:
  curl -s -X POST http://192.168.7.205:1118/mcp \
      -H "Content-Type: application/json" \
      -d '{
        "jsonrpc":"2.0",
        "method":"adhd.cluster.join",
        "params":{
          "name":"honeypot_<timestamp>",
          "adhd.mcp":"http://192.168.7.205:9999/mcp",
          "alarm-a":"http://192.168.7.205:1111/mcp",
          "alarm-b":"http://192.168.7.205:1112/mcp",
          "honeypot-tools":[{
            "name":"decoy_tool",
            "description":"Test decoy"
          }]
        }
      }'
```

## Trust Rung Chain

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                        TRUST RUNG CHAIN                                    │
└─────────────────────────────────────────────────────────────────────────────┘

Rung 0 = Self (localhost)
Rung 2 = Verified peer (proxy capable)  
Rung 4 = Verified peer of peer
Rung 6 = Verified peer of peer of peer

Current chain:
  1118 (source)
    │
    └──trust_rung 2──► 1111 (prime)
                          │
                          └──trust_rung 2──► 50970 (verifier)

To verify:
  curl -s -X POST http://192.168.7.205:1118/mcp \
      -H "Content-Type: application/json" \
      -d '{"jsonrpc":"2.0","method":"adhd.isotope.peers","id":1}' \
      | jq '.result.peers[] | select(.trust_rung >= 2)'

Output:
  {
    "endpoint": "http://192.168.7.205:1111/mcp",
    "name": "prime",
    "role": "prime",
    "status": "active",
    "trust_rung": 2
  }
```

## Test Execution

```bash
# Discover all endpoints
curl http://192.168.7.205:19100/cluster

# Run full topology test
./test-mcp-proxy.sh

# Check smoke alarm status  
curl -s -X POST http://192.168.7.205:1111/mcp \
    -H "Content-Type: application/json" \
    -d '{"jsonrpc":"2.0","method":"adhd.lights.list","id":1}'

# Check peer trust rungs
curl -s -X POST http://192.168.7.205:1118/mcp \
    -H "Content-Type: application/json" \
    -d '{"jsonrpc":"2.0","method":"adhd.isotope.peers","id":1}'
```

---
Skill: topology_diagram
Created: 2026-04-23
Type: Documentation/Diagram