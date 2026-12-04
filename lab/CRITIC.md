# The critic's receipt

**Status:** implemented. `le.critic` runs the lab's FM carrier model at build time and
publishes the verdicts as reproducible feedback. This page records what it scores, what
a control is, and what the model still cannot show. It exists because a critique that
cannot change its own results is a slogan.

## What the critic is

One deterministic model (`scripts/critic-model.mjs`, about 320 lines) synthesises a mixed
stream, demodulates it, and reports eight outcomes: four failure modes (FM1–FM4) and four
verification criteria (VC1–VC4), each `pass` / `drift` / `violation`. The model is the
only source of the numbers; the site's charts are drawn from a committed summary, and a
freshness gate refuses a page that cannot state its snapshot.

The publish cycle is itself a rotation: an append-only ledger, ids allocated only when the
line lands, and a gate that refuses a gap, an unclosed cycle, or a `DEGRADED` rung.

## What changed on 2026-12-03

The model was frozen in the way that matters: it computed the series a control would
produce and then discarded it. Five properties were `todo` tests that could not pass —
FM1's verdict read only the no-decay branch, FM4's verdict was arithmetic on two
constants, VC3 could not fail, VC4's verdict was the literal `drift`, and `runAll` took
no rotation input. A model that cannot move cannot show that a defence moved it.

Now the research's mechanisms are **parameters**, and every mode is scored twice:

| control | value | modes | what it is |
| --- | --- | --- | --- |
| decay | 0.05 | FM1, VC2 | a tracking term (PLL/Kalman) on the accumulated drift |
| conflate | 0 | FM2 | a parser that keeps NULL, NOT_NULL and ZERO apart |
| claimant spend | 4 | FM4 | the ceiling split across claimants, not clamped per claimant |
| rotation period | 0 | FM1, VC2 | a period in ticks after which the accumulator resets |

| mode | undefended | controlled |
| --- | --- | --- |
| FM1 jitter-vs-tampering | violation | pass |
| FM2 tri-state collapse | violation | pass |
| FM3 side-channel bleed | violation | **violation** |
| FM4 sybil flood | violation | pass |
| VC1 separability | pass | pass |
| VC2 threshold | drift | pass |
| VC3 projection fidelity | pass | pass |
| VC4 forced-inclusion canary | violation | pass |

Seven of eight move. FM3 does not: the model has no control for a resolution that falls
while the primary metric stays flat, so it stays a violation. That residual is the point
— a table where every row is green would be a claim the model cannot support.

The test suite went from five `todo` to **10 pass, 0 todo**. The controlled computations
take their own random streams, so the baseline drift and threshold series are unchanged;
the snapshot moved because the summary gained fields, not because a number moved.

Two details worth keeping. The no-decay run crosses the 220 ceiling at tick 145 and ends
at 297.55; the decayed run saturates at 35.04. And the rotation period is accepted but
**0 in the published run**: with a period of five ticks the same seed peaks at 12.1, so
the page shows the capacity and does not take credit for it.

## What a control is, and what it is not

A control is a number, never an edit to a verdict. The verdict still comes out of the
series, setting a control back to its undefended value returns the baseline row, and the
baseline is published beside the controlled column rather than replaced by it. That is
the difference between *we improved the system* and *we improved the report*: only the
first is allowed to move a verdict, and the page has to show which one happened.

## The failing postulates

The critic's other half is the list of impossibilities the design cannot beat — P1–P10:
single-host TCB collapse, single-triangle attribution blindness, the grace-window race,
modulo-unwrapping aliasing, zero-latency passive observation, the fractional-rebuild
seam, and the four scaling ceilings. Each names its prior art, the curve it predicts, the
boundary the design enforces, and its state here. **All ten are projected**: this
repository contains no Quint module and no probabilistic model, so no postulate has a
test that can print a verdict.

The node-count boundary is the sharpest part of that list, because it is where a reviewer
should push:

- **1 node:** no security boundary — one trust boundary can rewrite the state and the
  validation angles together (Thompson, 1984).
- **2 nodes:** fail-stop only, no tie-breaker (Two Generals, 1975).
- **3 nodes:** tamper detection without attribution; a broken closure sum forces halt and
  burn and cannot name the liar (Jennison, 1958; Dwork–Lynch–Stockmeyer, 1988).
- **4 or more:** localisation, because overlapping triangles isolate one faulty vertex
  (Lamport–Shostak–Pease, 1982).

The lab's design runs at **one physical host**, stacking triplets across OS privilege
domains to buy the higher tiers. Which tier a stack actually reaches is not measured
here, and the document says so before the reader asks.

## Current state versus projection

The critic's scores carry one of three statuses: **measured** (from the hashed receipt),
**projection** (derived from a measured row by changing one input, with no run against
that configuration), or **history** (a measurement that no longer reproduces). A
projection names the input it changed and is never averaged with a measurement.

Two current numbers are kept apart for the same reason: the fleet scores **78** today
because the raw listeners have not closed, and the ingress stack scores **19** today when
a caller uses it. Both are measured; neither replaces the other. A research progression
quotes 81 and 60–73 for the earlier baselines; neither appears in a receipt here, so
neither is printed as measured.

## What the lab should take from it

- **A refusal that never happens costs zero.** A detector built on refusals scores an
  attack that is never refused as nothing, which is the Heartbleed case and the dead-proxy
  case already in the lab's own history.
- **A projection repeated is still a projection.** The status column is the discipline;
  an approximate figure quoted often enough does not become a measurement.
- **One residual beats an all-green table.** The verdict that cannot move is the evidence
  that the others moved for a reason.

## Limits

- It models a stream; it does not show a live service is safe. The only live-surface
  measurement is one probe, recorded as partial.
- It has no attribution model. VC4 checks a receipt; it does not name a caller.
- It does not credit rotation with a result, and the period is not the publish rotation
  in the ledger.
- FM3 has no control, so the controlled column is not all `pass`.

## Where it lives

- The site: `https://james-gibson.github.io/le.critic/` — `/charts` for the two columns,
  `/docs/postulates` for P1–P10 and the node counts, `/docs/progression` for the status
  ledger.
- The model: `le.critic/scripts/critic-model.mjs`; the contract in
  `le.critic/scripts/test/model.test.mjs`; the documentation contract in
  `le.critic/features/current-vs-projected.feature`.
