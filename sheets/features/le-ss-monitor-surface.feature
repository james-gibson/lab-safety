@lab-safety @le-ss @http @read-only
Feature: le.ss backing monitor exposes read-only local output
  As an operator
  I want to serve and rebuild le.ss on loopback
  So that local editing cannot expose or mutate anything beyond generated output

  Scenario: §1 The monitor identifies its surface
    Given the le.ss backing monitor is installed
    When I run "le-ss-monitor"
    Then a read-only loopback HTTP server serves "http://127.0.0.1:<port>/le.ss/"
    And GET / and GET /le.ss redirect to /le.ss/
    And the read-only health endpoint is "GET /healthz"
    And the read-only readiness endpoint is "GET /readyz"
    And the read-only status endpoint is "GET /status"

  Scenario: §2 Only read hazards are exposed to callers
    Given the le.ss monitor is serving a built le.ss pallet
    When I run "curl -i http://127.0.0.1:<port>/le.ss/"
    Then the response is generated output
    And no caller can write, exec, fetch egress, or invoke a hidden tool

  Scenario: §3 No extra tools or endpoints are composed
    Given the le.ss monitor is running
    When I run "curl -i http://127.0.0.1:<port>/status"
    Then only build status is returned
    And no process, file-write, shell, proxy, or upstream-fetch operation is offered

  Scenario: §4 Errors are plain and recoverable
    Given the le.ss monitor is running
    When I run "curl -i -X POST http://127.0.0.1:<port>/le.ss/"
    Then the response status is 405
    And the Allow header is "GET, HEAD"
    And a missing output file returns 404
    And a failed build returns not-ready health with build status

  Scenario: §5 Killing the monitor contains it
    Given the le.ss monitor has a rebuild in progress
    When I run "kill <pid>"
    Then the monitor stops serving
    And no caller-triggered work remains
    And generated output remains local

  Scenario: §6 Untrusted callers cannot reach host state
    Given the le.ss monitor is serving public generated output
    When I run "curl -i http://127.0.0.1:<port>/le.ss/../../<workspace>/secret"
    Then no file outside dist is returned
    And no request field chooses a command, root, upstream, or output path

  Scenario: §7 Only loopback callers can connect by scope
    Given the le.ss monitor is installed
    When I run "le-ss-monitor -addr <address>"
    Then a non-loopback address is refused
    And there is no caller authentication because no caller mutation exists

  Scenario: §8 Callers can read only served output and status
    Given the le.ss monitor is serving a built le.ss pallet
    When I run "curl -fsS http://127.0.0.1:<port>/le.ss/"
    Then the command exits 0
    And the response contains the le.ss mark
    And no repository paths or secrets are added by the monitor

  Scenario: §9 The transport is plain read-only HTTP
    Given the le.ss monitor is running
    When I run "curl -I http://127.0.0.1:<port>/le.ss/"
    Then HEAD is accepted
    And GET and HEAD are the only accepted methods
    And no session, upload, websocket, or streaming write is opened

  Scenario: §10 A failed rebuild reports failure without claiming readiness
    Given the le.ss monitor is watching source changes
    When I run "touch src/App.tsx"
    Then the checked le.ss build runs again
    And health reflects the new build result
    And a failed build returns not-ready rather than stale readiness

  Scenario: §11 No hazardous tools are present
    Given the le.ss monitor is running
    When I run "curl -i http://127.0.0.1:<port>/status"
    Then no hazardous output or tool inventory names hidden writes
    And no secrets are added by the monitor

  Scenario: §12 No egress is added
    Given the le.ss monitor is serving a built le.ss pallet
    When I run "curl -i http://127.0.0.1:<port>/le.ss/"
    Then no upstream request is made
    And no caller-chosen URL is contacted
    And no proxy or reverse egress path exists

  Scenario: §13 Stopping leaves no caller-triggered work
    Given the le.ss monitor is running
    When I run "kill <pid>"
    Then serving and source watching stop
    And generated output remains local
    And no caller request can restart work

  Scenario: §14 Only loopback transport is used
    Given the le.ss monitor is installed
    When I run "le-ss-monitor -addr <address>"
    Then a non-loopback bind address is refused
    And no DNS or external route is configured

  Scenario: §15 The sheet is canonicalisable
    Given this feature file exists
    When I run "scripts/validate_spec.py <workspace>/le-ss-monitor-surface.feature --brine <workspace>/brine"
    Then the command exits 0

  Scenario: §16 Declared and actual surface match
    Given this sheet and the le.ss monitor are present
    When I run "curl -i http://127.0.0.1:<port>/le.ss/"
    Then generated files under dist are served at /le.ss/
    And a missing generated output returns 404
    And a missing page returns generated 404.html when it exists
    And POST PUT PATCH DELETE and OPTIONS are refused
    And no served route or endpoint is undeclared

  Scenario: §17 The monitor serves the recorded alarm state read-only
    Given the le.ss monitor is running
    When I run "curl -i http://127.0.0.1:<port>/alarms"
    Then the response is the recorded alarm state as JSON
    And a missing alarm state returns an empty alarm list
    And a malformed alarm state returns 500 without its path or parse detail
    And no caller can write, acknowledge, clear, or repair an alarm
