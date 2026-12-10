@lab-safety @le-ss @taskd @spend @scheduled @egress
Feature: le.ss scheduled spend is bounded and compared with not monitoring
  As an operator of the lab
  I want the runner's paid decision request declared as its own condition
  So that the price of the forecast is visible beside the price of blindness

  Scenario: §1 The spend identifies its surface
    Given the le.ss task runner is scheduled
    When it runs one pass
    Then it makes one decision request to "https://opencode.ai/inference/go/systemone/v1/systemone"
    And it binds no port and serves no request
    And the key is read from the keychain item "jeb"

  Scenario: §2 The spend is bounded
    Given the runner is scheduled every 30 minutes
    When the last forecast is younger than "6h"
    Then no decision request is made
    And at most one decision request is made per pass
    And the measured allowance is "0.0002112" USD per request
    And the monthly ceiling at defaults is "0.026" USD

  Scenario: §3 The spend is charged to the monitored allowance
    Given the monthly meter is at "94%"
    When the decision response is recorded
    Then "usage.opencode.allowance" is stored in "forecast.json"
    And the alarm basis states the forecast's own allowance
    And the monitor's spend is part of the allowance it monitors

  Scenario: §4 The alternative is declared
    Given the operator can monitor or not monitor
    When the monthly limit is reached without monitoring
    Then the first sign is a refused paid-model call
    And paid-model work is blocked until the monthly reset
    And no forecast or usage alarm exists for that cycle
    And the sheet does not price the blocked work; an unknown loss is never zero

  Scenario: §5 A failed request does not retry
    Given the decision endpoint returns an error or the key is missing
    When the pass fails
    Then the task moves to "failed" with a capped error
    And no retry loop or fan-out is started
    And stopping the LaunchAgent stops the scheduled spend

  Scenario: §6 A caller cannot trigger the spend
    Given the runner has no inbound socket
    When a queue file names a URL, model, or header
    Then the runner ignores it
    And only the operator flags choose the endpoint and model

  Scenario: §7 The dry run is free of decision spend
    Given the operator runs "-dry-run"
    When the runner reads the plan meters
    Then it prints the state
    And it makes no decision request
    And no "usage.opencode.allowance" is consumed

  Scenario: §8 The spend is a decision, not authority
    Given the spend is recorded
    When the operator reads the alarm
    Then the owner action is stated and "action.auto" is false
    And the spend does not raise a plan, enable Extra Usage, or change a model
