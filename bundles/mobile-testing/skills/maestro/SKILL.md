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

Run `maestro list-devices` to see local simulators and emulators. Run `maestro start-device --platform=android` or `--platform=ios` to start one.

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
- Run `maestro check-syntax <file>` to validate a flow before you run it.

## Running

- One flow: `maestro test .maestro/login.yaml`.
- A suite: `maestro test .maestro/`.
- A chosen device: `maestro --device=<id> test .maestro/`. Get the ID from `maestro list-devices`.
- Watch mode while you edit: `maestro test -c .maestro/login.yaml`.
- To find selectors, run `maestro hierarchy` with the app on the screen you need. Add `--compact` for CSV output. Maestro Studio is a separate desktop app for picking elements visually. The CLI no longer bundles it.

## Debugging a failed run

1. Read the CLI output for the failing command and selector.
2. Open the run's artifact folder. It defaults to `~/.maestro/tests/<timestamp>/<flow>/`. Set it with `--test-output-dir`.
3. Look at `screenshots/`. It holds the screen at the failing step.
4. Look at `screen-hierarchy/`. It holds the view tree at that step. Check whether your selector's ID or text is in it.
5. Read `commands.json` for each step's status and error, and `logs/` for `maestro.log`, device logs and any `crash-report.txt`.
6. Add `takeScreenshot: <name>` before the failing step to capture intermediate states. Files land in `takeScreenshot/`.
7. `--debug-output=<dir>` moves only `maestro.log`. Screenshots and `commands.json` follow `--test-output-dir`.

To reproduce a bug, write the shortest flow that reaches the bad state and ends with an assertion that fails on the bug. Keep it as a regression test once the fix lands.

## CI

```
maestro test --format junit --output build/maestro-report.xml --test-output-dir build/maestro-artifacts .maestro/
```

- `--format junit` writes the report to `--output`, default `report.xml`, outside the artifact folder. `--format html` gives a readable report.
- Upload both the report and the artifact folder from failed jobs.
- Set `MAESTRO_CLI_NO_ANALYTICS=true` and `MAESTRO_DISABLE_UPDATE_CHECK=true` in CI.
- `--shard-split=<n>` spreads flows across n connected devices.
- Install the app build on the device before `maestro test`. Maestro launches an installed app. It does not build one.

See [references/commands.md](references/commands.md) for exact command syntax.

## Source

Grounded in the Maestro documentation, https://github.com/mobile-dev-inc/maestro-docs at commit 6049edc146a5bf3f50c0f15a236147ebc19dc99e, licensed Apache-2.0. CLI flags were checked against https://github.com/mobile-dev-inc/maestro at commit c197ffccae72714262c009b1e3eba63e28451458 (Apache-2.0) and `maestro` 2.12.1 help output.
