# Gherkin Conventions for MCP Proxy Testing

## Background

This document outlines the Gherkin conventions used for testing the MCP proxy chain in the lab-safety project. These conventions are used to validate federated skill discovery, trust rungs, honeypots, and smoke alarms.

## Feature Template

```gherkin
Feature: Multi-Layer MCP Skill Proxy Verification
  Verify dynamically named skill on one endpoint can be discovered and invoked from another
  through the proxy chain, including reflection, routing, and trace validation.
```

## Scenario Patterns

### Endpoint Reachability

```gherkin
Scenario: Endpoint is reachable
  Given SOURCE_ENDPOINT is reachable
  When health check is sent
  Then response includes status
```

### Instance Discovery

```gherkin
Scenario: Instance is discovered
  Given SOURCE_ENDPOINT is reachable
  When isotope.instance is called
  Then unique instance identifier is returned
```

### Trust Rung Validation

```gherkin
Scenario: Peer has trust_rung >= 2
  Given SOURCE_ENDPOINT has peers
  When isotope.peers is called
  Then peer includes endpoint with trust_rung >= 2
```

### Proxy Tool (Known Bug Detection)

```gherkin
Scenario: Proxy method is missing
  Given adhd.proxy is in tools/list
  When adhd.proxy is called as method
  Then error: Method not found
```

### Honeypot / Decoy Testing

```gherkin
Scenario: Honeypot callable but fails
  Given cluster has honeypot-tools registered
  When decoy tool is INVOKED (trouble maker tests it)
  Then invocation FAILS (expected)
  And smoke alarms detect the disturbance
```

### Smoke Alarm Forwarding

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
| trust_rung | Chain of trust (2 = verified proxy) |
| honeypot | Decoy tool - appears but fails |
| smoke alarm | Internal monitoring |
| isotope | Unique instance ID |

## Known Issues (for reference)

1. **adhd.proxy**: Method missing from handler switch
2. **adhd.proxy**: tools/call argument parsing broken
3. **adhd.hurl.run**: Internal hurl flag issue
4. **cluster.join**: Only registers decoy honeypots

## Test Execution

```bash
./test-mcp-proxy.sh           # Run tests
./test-mcp-proxy.sh --help     # Show help
./test-mcp-proxy.sh --cleanup # Clean up artifacts
```

## Output Format

Tests output:
- PASS/FAIL per scenario with timestamp
- Expected vs Actual comparison
- JSON summary at end

```json
{
  "passed": 16,
  "failed": 0,
  "result": "pass",
  "trust_rung_recommendation": "up"
}
```