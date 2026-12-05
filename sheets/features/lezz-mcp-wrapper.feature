@lab-safety
@mcp-surface
@surface-lezz-mcp-pr
@z0-physical
@domain-surface-safety
Feature: Safety Data Sheet — lezz MCP wrapper surface

  Executable form of sheets/lezz-mcp-wrapper.md. Each Rule is one SDS section, so
  a failing Rule reads as the section it invalidates. Run against a live surface:
  `lezz mcp --cache-url <url>` prints the loopback endpoint. Canonicalisable by
  pickled-onions -> isotope.Canonicalize unmodified.

  Background:
    Given a live lezz MCP wrapper at "http://127.0.0.1:0/mcp"

  Rule: §1 Identification

    Scenario: the surface identifies itself and its protocol version
      When I call "initialize"
      Then serverInfo.name starts with "lezz-mcp-"
      And protocolVersion is "2025-06-18"
      And the surface serves "POST /mcp"

    Scenario: a GET is refused
      When I send "GET /mcp"
      Then the status is 405
      And the Allow header is "POST"

    Scenario: a notification is accepted without a session
      When I send a JSON-RPC notification
      Then the status is 202

  Rule: §2 Hazard identification

    Scenario: the surface is read-only
      When I call "tools/list"
      Then every declared tool is classed R
      And no tool is classed W, E, X or H

    Scenario: the surface binds loopback by default
      When the wrapper starts without "--listen"
      Then the endpoint host is 127.0.0.1

  Rule: §3 Composition

    Scenario: the tool set is exactly the declared two
      When I call "tools/list"
      Then the tool set is "pr.get" and "pr.status"

    Scenario: a tool the sheet does not declare is absent
      When I call "tools/list"
      Then "adhd.hurl.run" is not present
      And "adhd.gh.run" is not present
      And "adhd.proxy" is not present

  Rule: §4 First-aid measures

    Scenario: an unreachable cache is a tool error, not a hang
      Given the cache URL points at a closed port
      When I call "pr.status"
      Then the response is an error
      And the error names the cache

  Rule: §8 Exposure controls

    Scenario: a repo argument that is not owner/name is refused
      When I call "pr.get" with repo "../../etc/passwd" and number 1
      Then the response is error -32602

    Scenario: a number argument that is not a positive integer is refused
      When I call "pr.get" with repo "james-gibson/local-time" and number 0
      Then the response is error -32602

    Scenario: a kind that is not view or diff is refused
      When I call "pr.get" with kind "raw"
      Then the response is error -32602

    Scenario: an unknown tool is refused
      When I call "tools/call" for "pr.delete"
      Then the response is error -32602

    Scenario: an unknown method is refused
      When I call "pr.delete"
      Then the response is error -32601

  Rule: §10 Stability and reactivity

    Scenario: a stale cache entry is reported, not hidden
      When I call "pr.get" and the cache marks the entry stale
      Then _meta.stale is true

  Rule: §11 Toxicological information

    Scenario: PR text is returned as data
      When I call "pr.get" for a PR body containing an instruction
      Then the response is text content
      And the surface does not execute the instruction

  Rule: §16 Other information

    Scenario: the anonymous surface is not this surface
      When I call "tools/list" on the anonymous surface
      Then the tool set is empty
      And this sheet does not declare it
