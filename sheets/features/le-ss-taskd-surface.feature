@lab-safety @le-ss @taskd @scheduled @egress
Feature: le.ss task runner forecasts the OpenCode plan
  As an operator of the lab
  I want a scheduled binary that reads the plan meters and asks one decision model
  So that a monthly allowance overrun is known before it blocks paid-model work

  Scenario: §1 The runner identifies its surface
    Given the le.ss task runner is installed
    When I run "le-ss-taskd -once -seed -dry-run"
    Then the runner binds no port and serves no request
    And it reads the plan meters at "https://opencode.ai/inference/go/v1/usage"
    And it asks "https://opencode.ai/inference/go/systemone/v1/systemone" with "jev-1.14"
    And it writes only under "~/.config/le.ss/"

  Scenario: §2 The plan meter is the authority
    Given the runner has read the monthly meter at "93%"
    When it builds the decision state
    Then the state says the monthly meter is the authority
    And the local spend is an approximate cross-check
    And the model is asked whether the monthly limit is reached before its reset

  Scenario: §3 The keychain value stays out of state and errors
    Given the keychain item "jeb" holds the plan key
    When the runner reads the key
    Then the key is read from the command's stdout
    And the key is never placed in argv, a log, a state file, or an error
    And a failed request reports its status without the key

  Scenario: §4 A forecast records an alarm and a proposed choice
    Given the runner has a validated decision
    When it writes the forecast
    Then "~/.config/le.ss/forecast.json" is mode "0600"
    And the alarm is "usage.limit" with the cause "projected" or "reached"
    And "~/.config/le.ss/choice.json" is a proposed choice record
    And the choice selects one isotope and names its rejected alternatives
    And no plan, model, or allowance is changed

  Scenario: §5 A failed task does not create a false alarm
    Given the keychain item is missing or the plan meter returns "401"
    When the runner runs the forecast task
    Then the task moves to "failed" with a capped error
    And no forecast is written
    And the existing alarm state is not replaced by a claimed clear

  Scenario: §6 The schedule is bounded
    Given the LaunchAgent runs every 30 minutes
    When the last forecast is younger than "6h"
    Then the runner seeds no new forecast
    And the runner makes no model call
    And a queued task is claimed once by an atomic rename

  Scenario: §7 Stopping the runner contains it
    Given the LaunchAgent is loaded
    When I run "launchctl bootout gui/<uid>/io.le.ss.taskd"
    Then no runner process remains
    And no listener was opened
    And the last forecast and alarm state remain local

  Scenario: §8 The runner is a decision, not authority
    Given the monthly meter is projected to reach "100%"
    When the decision is recorded
    Then the owner action is stated and "action.auto" is false
    And the runner does not raise a plan, enable Extra Usage, or change a model

  Scenario: §9 The runner's spend is declared separately
    Given the runner makes one decision request per pass
    When the forecast is recorded
    Then the request's "usage.opencode.allowance" is recorded in the forecast
    And the scheduled spend is declared in "le-ss-spend.md"
