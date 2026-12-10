@lab-safety @le-ss @mcp-surface @read-only
Feature: le.ss resolve MCP exposes one read-only authority guard
  As an operator of the lab
  I want le.ss to resolve known problems through one verified guard
  So that no transport can acquire authority the manifest and claim do not grant

  Scenario: §1 The resolver identifies its surface
    Given the le.ss resolver is installed
    When I run "le-ss-resolve-mcp -manifest <manifest> -claim <claim>"
    Then the server identifies itself as "le.ss-resolve"
    And the protocol version is "2024-11-05"
    And the default transport is stdio JSON-RPC over stdin and stdout
    And an optional loopback HTTP endpoint serves "POST /mcp"

  Scenario: §2 Only read decisions are exposed to callers
    Given the resolver is serving the published lab-safety manifest
    When I run "le-ss-resolve-mcp -addr 127.0.0.1:<port>"
    Then the only tools are "resolve.observe", "resolve.plan", and "resolve.receipt"
    And every tool returns the guard's decision
    And no caller can write, exec, fetch egress, or invoke a hidden tool

  Scenario: §3 No extra tools or endpoints are composed
    Given the resolver is running
    When I request "tools/list"
    Then no fix, lifecycle, proxy, upload, or admin tool is served
    And the served tool list is exactly the read actions the manifest declares
    And an action absent from the manifest is not invented by the transport

  Scenario: §4 Errors are decisions rather than silent repairs
    Given the resolver is running
    When I call "resolve.observe" without a required field
    Then the response is a JSON-RPC error for invalid arguments
    And an unknown method returns method not found
    And an unknown tool returns invalid params
    And a malformed message returns parse error
    And a denied call is "isError" with the guard's decision, not a transport failure
    And no error echo includes a document path or a secret

  Scenario: §5 Stopping the resolver contains it
    Given the resolver is serving a request
    When I run "kill <pid>"
    Then the service stops listening or reading stdin
    And no caller request can restart it
    And no state file is written

  Scenario: §6 Untrusted callers cannot widen the claim
    Given a claim whose scope is "resolve.*"
    When I request a target outside that scope
    Then the guard returns "path-needed" for read
    And a capability the claim does not grant is denied
    And a child claim that widens the parent is denied
    And the caller cannot choose the manifest, claim, or safety data sheet path

  Scenario: §7 Handling requires the manifest, claim, isotope, and slow verification
    Given the resolver has loaded the manifest and the seed/claim
    When I call a read tool with a signed isotope and slow verification
    Then the guard checks the claim lease, rung, scope, and capabilities
    And the guard checks the isotope identity, rung, and capabilities
    And the guard checks the transport handshake and the expected nonce
    And the guard computes the composition hash over the claim and isotope
    And the guard records a verified result before it allows the call

  Scenario: §8 A caller at rung 0 reads only the declared decision
    Given the resolver is running with a read-only claim
    When I call "resolve.observe"
    Then the caller receives the guard's decision as JSON
    And the caller receives no secret, environment value, or document path
    And the caller cannot acknowledge, clear, or repair an alarm
    And no write, exec, or egress operation is reachable at rung 0

  Scenario: §9 The transport is stateless JSON-RPC
    Given the resolver is serving over stdio or loopback HTTP
    When I send "initialize" and then "tools/call"
    Then every call is checked against the same guard
    And no session, cookie, upload, websocket, or streaming write is opened
    And a notification returns no response
    And a message larger than one MiB is refused

  Scenario: §10 A bad message does not change the decision path
    Given the resolver is running
    When I send a malformed JSON line
    Then the resolver answers parse error and keeps serving
    And a transport wobble freezes the caller rather than retrying
    And a failed signature never becomes a successful fix
    And stdout carries only JSON-RPC responses

  Scenario: §11 The hazardous cases are denied or warned, never auto-fixed
    Given a claim with "authority=false"
    When I call a read tool
    Then the decision continues with a warning
    And any non-read action is denied
    And an unverified isotope warns for read and denies for non-read
    And "auto" is denied unless the manifest explicitly allows it
    And a composition mismatch returns "wobble" with retry false

  Scenario: §12 No egress is added
    Given the resolver is serving a decision
    When I call a read tool
    Then no upstream request is made
    And no caller-chosen URL is contacted
    And no proxy or reverse egress path exists
    And the manifest, claim, and safety data sheet are local files

  Scenario: §13 Disposal leaves no caller-triggered work
    Given the resolver is running
    When I stop the process or close stdin
    Then serving and reading stop
    And no secret or claim is retained in a state file
    And no background job outlives the process

  Scenario: §14 Only loopback transport is permitted
    Given the resolver is installed
    When I run "le-ss-resolve-mcp -addr <address>"
    Then a non-loopback bind address is refused
    And stdio is the default with no listener
    And no DNS or external route is configured

  Scenario: §15 The sheet is canonicalisable
    Given this feature file exists
    When I run "scripts/validate_spec.py <workspace>/le-ss-resolve-surface.feature --brine <workspace>/brine"
    Then the command exits 0
    And the isotope token is stable across two runs

  Scenario: §16 Declared and actual surface match
    Given this sheet and the le.ss resolver are present
    When I request "tools/list" from the live service
    Then the served tools match the three tools declared in §3
    And no declared read tool is absent from the service
    And no served tool is undeclared
    And the published manifest declares only read resolution actions

  Scenario: §17 A refusal is a decision, not a retry
    Given the resolver has denied a call
    When the caller reads the decision
    Then the kind is "deny", "path-needed", or "wobble"
    And only a wobble sets retry false
    And every other refusal explains the missing path or authority
    And no refusal is silently converted into an allow
