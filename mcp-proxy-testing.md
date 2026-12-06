# MCP Proxy Testing Conventions

## Overview

Conventions for testing the MCP (Multiple Conditional Proxy) chain in lab-safety, including federated skill discovery, trust rungs, honeypots, and smoke alarms.

## Feature Template

```gherkin
Feature: Multi-Layer MCP Skill Proxy Verification
  Verify dynamically named skill on one endpoint can be discovered and invoked from another
  through the proxy chain, including reflection, routing, and trace validation.
```

## Scenario Patterns

### 1. Endpoint Reachability

```gherkin
Scenario: Endpoint is reachable
  Given SOURCE_ENDPOINT is reachable
  When health check is sent
  Then response includes status
```

### 2. Instance Discovery

```gherkin
Scenario: Instance is discovered
  Given SOURCE_ENDPOINT is reachable
  When isotope.instance is called
  Then unique instance identifier is returned
```

### 3. Trust Rung Validation

```gherkin
Scenario: Peer has trust_rung >= 2
  Given SOURCE_ENDPOINT has peers
  When isotope.peers is called
  Then peer includes endpoint with trust_rung >= 2
```

### 4. Proxy Tool Bug Detection

```gherkin
Scenario: Proxy method is missing
  Given adhd.proxy is in tools/list
  When adhd.proxy is called as method
  Then error: Method not found
```

### 5. Honeypot/Decoy Testing

```gherkin
Scenario: Honeypot callable but fails
  Given cluster has honeypot-tools registered
  When decoy tool is INVOKED (trouble maker tests it)
  Then invocation FAILS (expected)
  And smoke alarms detect the disturbance
```

### 6. Smoke Alarm Forwarding

```gherkin
Scenario: Smoke alarm detects issue
  Given SWARM has smoke-alarm endpoints
  When smoke alarm DETECTS an issue
  Then alarm shows RED
```

## Key Terms

| Term | Meaning |
|------|--------|
| SOURCE_ENDPOINT | Endpoint where skill is registered |
| VERIFIER_ENDPOINT | Endpoint used to discover/invoke |
| trust_rung | Chain of trust (2 = verified proxy capable) |
| honeypot | Decoy tool - appears in tools/list but fails when called |
| smoke alarm | Internal monitoring that forwards logs |
| isotope | Unique instance identifier |

## Known Implementation Issues

1. **adhd.proxy**: Method missing from handler switch - add to method switch like adhd.status
2. **adhd.proxy**: tools/call argument parsing broken for nested call object
3. **adhd.hurl.run**: Internal hurl flag issue in container
4. **cluster.join**: Only registers decoy honeypots, not callable skills

## Test Execution

```bash
./test-mcp-proxy.sh           # Run tests
./test-mcp-proxy.sh --help     # Show help
./test-mcp-proxy.sh --cleanup # Clean up artifacts
```

## Output Format

Tests output PASS/FAIL per scenario with:
- UTC timestamp
- Expected vs Actual comparison  
- Gherkin given/when/then
- Fix recommendations for bugs

JSON summary at end:
```json
{
  "passed": 16,
  "failed": 0,
  "result": "pass",
  "trust_rung_recommendation": "up"
}
```

## Chain Topology

```
1118 (source)
  |
  +-> 1111 (prime, trust_rung 2)
        |
        +-> 50970 (verifier)
```

Smoke alarms at 1111/1112 monitor peer reachability and forward internally.

---
Updated: 2026-04-23