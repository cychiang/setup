---
name: maestro
description: "Writes, runs and debugs Maestro end-to-end UI tests for iOS and Android apps, as YAML flows driven by the maestro CLI. Covers project layout, stable selectors, waits without sleeps, reusable subflows, secrets through env vars, JUnit output for CI, and reading the artifacts of a failed run. Use when adding or fixing end-to-end or UI tests for an iOS or Android app (native, React Native or Flutter), automating mobile test runs locally or in CI, or reproducing a mobile bug as a repeatable flow."
---

# Maestro

Maestro drives a real app on a simulator, emulator or device from the outside. A test is a YAML file called a flow. Maestro waits for the UI to settle by itself, so flows need no sleeps.

## When to use Maestro

- Use Maestro for black-box user journeys that should run on both iOS and Android from one set of files. It works the same for native, React Native and Flutter apps.
- Use XCUITest or Espresso for white-box tests that live in the app's Xcode or Gradle project and need app internals.
- Use Detox when a React Native team wants gray-box tests written in JavaScript.
- Use Appium when tests must be written in a general-purpose language through WebDriver.

## Install check

Run `maestro --version`. If it fails, stop and tell the user. Do not install Maestro yourself. Point the user to the official install guide at https://docs.maestro.dev/maestro-cli/how-to-install-maestro-cli. The CLI needs Java 17 or later. iOS needs Xcode. Android needs the Android SDK.

Run `maestro list-devices` to see local simulators and emulators, and add `--platform=ios` or `--platform=android` to filter. Run `maestro start-device --platform=android` or `--platform=ios` to start one. `--device-model`, `--device-os` and `--device-locale` (such as `de_DE`) pick the model, OS version and language. Shut down any device you started when you finish.

## Project layout

```
.maestro/
  config.yaml
  login.yaml
  checkout.yaml
  subflows/
    sign_in.yaml
```

- Keep flows in `.maestro/` at the repo root.
- `maestro test .maestro/` runs only the top-level flows in that folder. Subfolders such as `subflows/` are skipped. That is where reusable pieces go.
- To run flows in subfolders, list them in `config.yaml`:

```yaml
flows:
  - "*"
  - "auth/*"
  - "!subflows/**"
```

- Add `tags` to a flow header and filter with `--include-tags=smoke` or `--exclude-tags=wip`.

## Writing a flow

A flow has a header, a `---` line, then a list of commands.

```yaml
appId: com.example.app
tags:
  - smoke
---
- launchApp:
    clearState: true
- tapOn:
    id: "email_input"
- inputText: ${USERNAME}
- tapOn:
    id: "password_input"
- inputText: ${PASSWORD}
- hideKeyboard
- tapOn:
    id: "login_button"
- assertVisible:
    id: "home_header"
```

- Start each flow with `launchApp` and `clearState: true`, so each run starts clean and flows do not depend on each other.
- Tap by `id` before text. Text breaks on copy changes and translations.
- End each user action with an assertion. `assertVisible` and `assertNotVisible` retry for up to 7 seconds.
- Assert content that shows only when the screen works, such as a loaded list item or a computed total. Do not assert the button or tab that opened the screen. It is still visible when the screen fails to load.
- Use `scrollUntilVisible` to reach items below the fold. Plain `scroll` is one swipe up.
- Move shared steps such as sign-in into a subflow and call it with `runFlow`. Pass inputs through `env`:

```yaml
- runFlow:
    file: subflows/sign_in.yaml
    env:
      USER_ROLE: "admin"
```

- Branch on platform or optional popups with `runFlow` and `when`, for example `when: { platform: iOS }` or `when: { visible: "Dismiss" }`.

## Secrets

- Never hard-code credentials, tokens or API keys in a flow. Flows get committed.
- Read them as `${NAME}` and pass them at run time from the shell: `maestro test -e USERNAME="$TEST_USER" -e PASSWORD="$TEST_PASS" .maestro/`.
- Shell variables prefixed with `MAESTRO_` reach flows automatically, which suits CI secret stores.
- Give non-secret values a default inline: `${USERNAME || "guest"}`.

## Selectors and flakiness

- Ask for stable IDs in app code. The `id` selector matches:
  - React Native: `testID`.
  - iOS (UIKit, SwiftUI): `accessibilityIdentifier`.
  - Android views: the resource ID (`android:id`).
  - Jetpack Compose: `testTag`, with `testTagsAsResourceId = true` set in semantics.
  - Flutter: `Semantics(identifier: ...)`. Flutter `Key`s are invisible to Maestro.
- `text` and `id` are regular expressions. Escape `$`, `[` and similar characters.
- Use `index`, or relational selectors such as `below` and `rightOf`, only when an ID is not possible.
- Avoid coordinates (`point`). They break across screen sizes.
- Do not add fixed delays. When something takes longer than 7 seconds, use `extendedWaitUntil` with `visible` or `notVisible` and a `timeout` in milliseconds.
- Use `waitForAnimationToEnd` for long animations. Use `retryTapIfNoChange: true` on a `tapOn` that fires before the UI responds.
- Run `maestro check-syntax <file>...` to validate flows before you run them. It takes several files, or `-` for stdin, reports every problem at once, and prints JSON with `--format=JSON`. It does not check JavaScript or whether a command works on a given platform.

## Running

- One flow: `maestro test .maestro/login.yaml`.
- A suite: `maestro test .maestro/`.
- A chosen device: `maestro --device=<id> test .maestro/`. Get the ID from `maestro list-devices`. `--platform=ios` or `--platform=android` picks the platform when both kinds of device are running.
- Watch mode while you edit: `maestro test -c .maestro/login.yaml`.
- To find selectors, run `maestro hierarchy` with the app on the screen you need. Add `--compact` for CSV output. Maestro Studio is a separate desktop app for picking elements visually. The CLI no longer bundles it.
- To drive a device from an agent session, `maestro mcp` serves Maestro's device commands as MCP tools over stdio.
- To film a flow for a bug report, run `maestro record <flow> [<output.mp4>]`.

## One command for local runs

When the tests run only on a developer's machine, not in CI, give the project one command with a clear pass or fail. Copy [scripts/run-local.sh](scripts/run-local.sh) into the project, for example as `scripts/e2e.sh`, so the project owns it.

```
scripts/e2e.sh                                   # full run: all flows in .maestro/
scripts/e2e.sh --device=<id>                     # full run on one device
scripts/e2e.sh --device=<id> .maestro/login.yaml # partial run while you work
```

- It runs `maestro test` with a JUnit report at `build/maestro/report.xml` and artifacts in `build/maestro/artifacts/`. Set `MAESTRO_OUT` to change the folder. Each run replaces only those two. Other files in the folder are kept.
- It ends with one `PASS:` or `FAIL:` line and a matching exit code.
- It fails when no report was written, the report lists no flows, a flow was skipped, or a flow failed.
- A full run with `--platform` records which commit passed. See "Gate a release on the commit that passed".
- List every flow that must run in `.maestro/expected-flows.txt`, one flow `name:` per line. On a full run, a listed flow that did not run fails the command by name. Without the file, the command still fails when no flows ran.
- Options alone, such as `--device`, still give a full run of `.maestro/`. Naming flow files or filtering by tag gives a partial run: the expected list is not checked, and the result line says `PASS (PARTIAL)`. Only a full run is proof that the suite passes.
- Boot the device first, and shut it down afterwards if you started it.

## Gate a release on the commit that passed

A release must ship the commit the flows passed on, on every platform.

- Build and install the app from the same clean checkout right before the run. Keep build outputs in `.gitignore`. The record says which commit was checked out when the flows passed. It can't prove the installed app was built from it, so the release command builds from that commit too.
- A full run of `run-local.sh` with `--platform=ios` or `--platform=android`, from a checkout with no uncommitted changes anywhere in the repository, writes `build/maestro/passed-<platform>.txt`. The file holds the commit and the flows that passed. The commit and the clean state are read before the flows start and again when they finish. A run that starts with uncommitted changes, or during which someone commits, switches branch or edits a file, passes but records nothing, and says so.
- Copy [scripts/verify-pass.sh](scripts/verify-pass.sh) into the project. `verify-pass.sh ios android` fails in these cases:
  - a platform has no record;
  - a platform passed on another commit, or its record names another platform;
  - the checkout has uncommitted changes;
  - a flow in `.maestro/expected-flows.txt` is not in the record.
- The project's release command runs `verify-pass.sh` and checks CI for the same commit, for example with `gh run list --commit "$(git rev-parse HEAD)" --json status,conclusion`. CI is green only when at least one run exists and every run has completed with `success`. No runs, or a run still in progress, is not green. The command stops when either check fails.
- The release command never uploads a build or pushes a tag without the user's confirmation. It shows what it will do first.

## Debugging a failed run

1. Read the CLI output for the failing command and selector.
2. Open the run's artifact folder, `~/.maestro/tests/<timestamp>/<flow name>/` by default. The folder takes the flow's `name:`, or its file name when there is none. `maestro.log` sits one level up, in the timestamp folder.
3. Look at `screenshots/`. Only a failed flow has it. It holds the screen at the failing step.
4. Look at `screen-hierarchy/`, also only on failure. It holds the view tree at that step. Check whether your selector's ID or text is in it.
5. Read `commands.json` for each step's status and error, `manifest.json` for the flow's summary, and `logs/` for device logs and any `crash-report.txt`.
6. Add `takeScreenshot: <name>` before the failing step to capture intermediate states. Files land in `takeScreenshot/`.
7. `--test-output-dir=<dir>` moves the flow folders to `<dir>/<timestamp>/<flow name>/`, but `maestro.log` stays under `~/.maestro/tests`. `--debug-output=<dir>` moves both.

To reproduce a bug, write the shortest flow that reaches the bad state and ends with an assertion that fails on the bug. Keep it as a regression test once the fix lands.

## CI

```
maestro test --format junit --output build/maestro-report.xml \
  --debug-output build/maestro-artifacts --flatten-debug-output .maestro/
```

- `--debug-output` with `--flatten-debug-output` puts `maestro.log` and every flow folder in one fixed path, with no timestamp folder, which is what an upload step needs. Do not pair `--flatten-debug-output` with `--test-output-dir`: in 2.14.0 that run wrote no artifacts anywhere.
- `--format junit` writes the report to `--output`, default `report.xml`, outside the artifact folder. `--format html` or `html-detailed` gives a readable report. Without `--format`, no report is written.
- Upload both the report and the artifact folder from failed jobs.
- Set `MAESTRO_CLI_NO_ANALYTICS=true` and `MAESTRO_DISABLE_UPDATE_CHECK=true` in CI.
- `--shard-split=<n>` spreads flows across n connected devices. `--shard-all=<n>` runs every flow on each of n devices.
- Install the app build on the device before `maestro test`. Maestro launches an installed app. It does not build one.

### A job that runs no flows must fail

A green job must mean flows ran and passed. `scripts/run-local.sh` makes the checks below and works in CI too. Maestro itself exits 1 when a folder has no flows or when tags filter out every flow. The usual way to a hollow green is around Maestro: a step skipped because a secret is missing, or a script that exits 0 early.

- When a secret or input the flows need is missing, fail the job with a message naming it. Do not skip the step.
- After the run, check the JUnit report. Fail when it is missing, has no `<testcase>`, has a `<skipped`, or lacks a flow you expect by name.

```sh
r=build/maestro-report.xml
test -s "$r" || { echo "no Maestro report: no flows ran"; exit 1; }
grep -q '<testcase ' "$r" || { echo "Maestro report has no flows"; exit 1; }
! grep -q '<skipped' "$r" || { echo "Maestro skipped flows"; exit 1; }
```

See [references/commands.md](references/commands.md) for exact command syntax.

## Source

Grounded in the Maestro documentation, https://github.com/mobile-dev-inc/maestro-docs at commit 6049edc146a5bf3f50c0f15a236147ebc19dc99e, licensed Apache-2.0. CLI flags were checked against https://github.com/mobile-dev-inc/maestro at commit c197ffccae72714262c009b1e3eba63e28451458 (Apache-2.0) and `maestro` 2.14.0 help output. Exit codes and artifact layouts were checked by running 2.14.0 on an iOS 26.3 simulator.
