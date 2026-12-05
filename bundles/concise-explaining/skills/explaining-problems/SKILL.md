---
name: explaining-problems
description: "Explains a problem and its solution so a reader can follow the reasoning and trust the result. Gives a fixed shape for bug reports, incident write-ups, PR descriptions and design trade-offs, from symptom to cause to evidence to fix, and a shape for laying out options before a decision. Use when explaining a bug, a root cause, an incident or a fix, explaining a design choice or trade-off, writing the why section of a PR description, or answering questions like why did X happen or what should we do."
---

# Explaining problems

A problem write-up has one job. The reader should know what broke, why, what changed, and how sure you are, without asking a follow-up question. Write each sentence by the rules in **concise-explaining**. This skill sets the order and the content.

## Explaining a problem and its fix

Use this order for bug reports, incident write-ups, and the why section of a PR. Skip a step only when it has nothing to say.

1. **Symptom.** What someone saw, in their terms. Quote the error, the wrong value, or the slow page.
2. **Impact.** Who was hit, how many, for how long, and what it cost. Say if it is still happening.
3. **Cause.** Trace back to the first step that went wrong, not the line that crashed. Write the chain as short links. "A did B, so C happened."
4. **Evidence.** Show what supports the cause. Use logs, a repro, a measurement, or a diff. Label each claim.
   - *Measured.* You ran it or saw it. Give the command, the log line, or the number.
   - *Inferred.* It follows from measured facts. Name those facts.
   - *Guess.* It fits, but you did not check it. Say what would check it.
5. **Fix.** What changed and where. Then say why this fix beats the alternatives you considered, in one line each. A guard that hides bad state is not a fix. Say so if that is what shipped.
6. **Verification.** How you know it works. Name the test, the repro that now passes, or the metric before and after.
7. **Open.** What you did not fix, did not check, or still do not understand. Give each item an owner or a next step.

An incident write-up adds a timeline. Keep it to the moments that changed the outcome. These are detection, diagnosis, mitigation, and resolution.

## Explaining options for a decision

Use this order when the reader must choose, or when you explain a choice already made.

1. **Decision.** The question in one sentence, and the deadline if there is one.
2. **Options.** Two to four real options. Include "do nothing" when it is viable.
3. **Criteria.** What matters, in priority order. Examples are cost, risk, time to ship, and reversibility.
4. **Comparison.** Score each option on each criterion. A table fits here.
5. **Recommendation.** Pick one and give the deciding reason.
6. **What would change it.** Name the fact or event that would flip the choice. This tells the reader what to watch.

For a choice already made, keep the same order. The recommendation becomes "we chose", and the rejected options stay in, with the reason each lost.

## Rules

- Separate what you know from what you think. Never let a guess read like a fact.
- Name the first wrong step. "The cache was stale" is a symptom. "The writer skipped invalidation when the key had a prefix" is a cause.
- Show the reader where to look. Link the log, the commit, the dashboard, or the test.
- State the remaining risk plainly. A reader trusts a write-up that admits its gaps more than one that claims none.
- Match length to stakes. A one-line typo fix needs one line. An outage needs every step.

## Example

Before:

> Fixed the login issue. There was a problem with sessions that caused some users to get logged out. Updated the session handling and it should be good now.

After:

> **Symptom.** About 4 percent of users were logged out within 5 minutes of signing in (measured, auth logs, 12 to 14 March).
>
> **Cause.** The session cookie was set with `Max-Age=300` when the config value `SESSION_TTL` was missing. Commit `a1b2c3` renamed that key to `SESSION_TTL_SECONDS` in config but not in `auth/session.go`, so the code fell back to its 300-second default (inferred from the diff and the cookie headers).
>
> **Fix.** Read the new key name, and fail at startup when it is missing. We rejected restoring the old key name, because the fallback would still hide the next rename.
>
> **Verified.** A new test starts the server without the key and expects a startup error. Logouts under 5 minutes dropped from 4 to 0.1 percent in the first 24 hours (measured).
>
> **Open.** We have not checked whether other config keys have silent defaults. Owner is the platform team.

## Before you send

- Could a reader repeat the cause chain from memory?
- Does every claim carry measured, inferred, or guess?
- Did you say why this fix and not another?
- Is anything still unknown said out loud?
