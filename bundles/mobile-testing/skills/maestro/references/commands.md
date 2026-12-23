# Maestro flow commands

Exact syntax for the commands most flows need. Each section names its source file in maestro-docs (commit 6049edc146a5bf3f50c0f15a236147ebc19dc99e, Apache-2.0). Command pages live under `api-reference/commands-available/`.

## Flow header

```yaml
appId: com.example.app      # Android package or iOS bundle ID
name: Login flow            # optional, used in reports
tags:
  - smoke
env:
  DEFAULT_ROLE: user        # constants for this flow
properties:
  testCaseId: "TC-101"      # extra JUnit properties
---
- launchApp
```

Sources: `flows/flow-control-and-logic/parameters-and-constants.md`, `flows/workspace-management/test-discovery-and-tags.md`, `flows/workspace-management/test-reports-and-artifacts.md`.

## App lifecycle

| Command | Syntax | Source |
| --- | --- | --- |
| Launch app under test | `- launchApp` | `launchapp.md` |
| Launch clean | `- launchApp: { clearState: true }` | `launchapp.md` |
| Launch and clear iOS Keychain | `- launchApp: { clearState: true, clearKeychain: true }` | `launchapp.md` |
| Resume without restart | `- launchApp: { stopApp: false }` | `launchapp.md` |
| Set permissions | `- launchApp: { permissions: { all: deny } }` | `launchapp.md` |
| Clear app data | `- clearState` or `- clearState: com.example.app` | `clearstate.md` |
| Stop app | `- stopApp` or `- stopApp: com.example.app` | `stopapp.md` |
| Open URL or deep link | `- openLink: myapp://settings` | `openlink.md` |

## Interaction

| Command | Syntax | Source |
| --- | --- | --- |
| Tap by ID | `- tapOn: { id: "login_button" }` | `tapon.md` |
| Tap by text | `- tapOn: "Log in"` | `tapon.md` |
| Tap Nth match (0-based) | `- tapOn: { id: "buy_button", index: 2 }` | `api-reference/selectors/core-selectors.md` |
| Retry an ignored tap | `- tapOn: { id: "x", retryTapIfNoChange: true }` | `tapon.md` |
| Tap if present | `- tapOn: { text: "Dismiss", optional: true }` | `flows/flow-control-and-logic/conditions.md` |
| Long press | `- longPressOn: { id: "view_id" }` | `longpresson.md` |
| Type text | `- inputText: "hello"` or `- inputText: ${USERNAME}` | `inputtext.md` |
| Random data | `- inputRandomEmail`, `- inputRandomText: { length: 11 }` | `inputtext.md` |
| Delete text | `- eraseText` (up to 50 chars) or `- eraseText: 10` | `erasetext.md` |
| Hide keyboard | `- hideKeyboard` | `hidekeyboard.md` |
| Back (Android, web) | `- back` | `back.md` |
| Press a key | `- pressKey: enter` | `presskey.md` |
| Copy element text | `- copyTextFrom: { id: "total" }`, then `${maestro.copiedText}` | `copytextfrom.md` |

## Scrolling and swiping

| Command | Syntax | Source |
| --- | --- | --- |
| One swipe up | `- scroll` | `scroll.md` |
| Scroll to element | `- scrollUntilVisible: { element: { id: "item_42" }, direction: DOWN }` | `scrolluntilvisible.md` |
| Swipe direction | `- swipe: { direction: LEFT }` | `swipe.md` |
| Swipe from element | `- swipe: { from: { id: "card" }, direction: UP }` | `swipe.md` |

`scrollUntilVisible` defaults: `direction: DOWN`, `timeout: 20000`, `speed: 40`, `visibilityPercentage: 100`.

## Assertions and waits

| Command | Syntax | Source |
| --- | --- | --- |
| Visible (waits up to 7 s) | `- assertVisible: { id: "home_header" }` | `assertvisible.md` |
| Visible and enabled | `- assertVisible: { text: "Pay", enabled: true }` | `assertvisible.md` |
| Not visible | `- assertNotVisible: "Loading"` | `assertnotvisible.md` |
| Longer wait | `- extendedWaitUntil: { visible: { id: "done" }, timeout: 30000 }` | `extendedwaituntil.md` |
| Wait for disappear | `- extendedWaitUntil: { notVisible: { id: "spinner" }, timeout: 10000 }` | `extendedwaituntil.md` |
| Wait for animation | `- waitForAnimationToEnd` or `- waitForAnimationToEnd: { timeout: 5000 }` | `waitforanimationtoend.md` |

## Reuse and branching

```yaml
- runFlow: subflows/sign_in.yaml

- runFlow:
    file: subflows/sign_in.yaml
    env:
      USER_ROLE: "admin"

- runFlow:
    when:
      platform: Android
    file: subflows/android-permissions.yaml

- runFlow:
    when:
      visible: "Dismiss"
    commands:
      - tapOn: "Dismiss"
```

Sources: `runflow.md`, `flows/flow-control-and-logic/conditions.md`. Constants passed with `env` override parent parameters of the same name.

## Selectors

| Selector | Matches | Source |
| --- | --- | --- |
| `id` | Android resource ID, iOS `accessibilityIdentifier`, React Native `testID`, Flutter Semantics `identifier` | `api-reference/selectors/core-selectors.md`, `introduction/get-started/supported-platform/` |
| `text` | Visible text, Android `contentDescription`, iOS `accessibilityLabel` | `api-reference/selectors/core-selectors.md` |
| `index` | Nth of several matches, 0-based | `api-reference/selectors/core-selectors.md` |
| `below`, `above`, `leftOf`, `rightOf` | Position relative to another element | `api-reference/selectors/relational-selectors.md` |
| `enabled`, `checked`, `focused`, `selected` | Element state | `assertvisible.md` |
| `point` | Coordinates such as `"50%,50%"`. Avoid. | `tapon.md` |

`text` and `id` are regular expressions. `text: ".*Continue.*"` is a partial match.

## Debugging

| Command | Syntax | Source |
| --- | --- | --- |
| Screenshot | `- takeScreenshot: LoginScreen` | `takescreenshot.md` |
| Screenshot of one element | `- takeScreenshot: { path: LoginForm, cropOn: { id: "login_form" } }` | `takescreenshot.md` |

Files land in the flow's `takeScreenshot/` folder. A path with `..` fails the flow.

## CLI

| Task | Command | Source |
| --- | --- | --- |
| Version | `maestro --version` | `maestro-cli/maestro-cli-commands-and-options.md` |
| List devices | `maestro list-devices` | same |
| Start a device | `maestro start-device --platform=ios` | same |
| Run flow or folder | `maestro test .maestro/` | same |
| Pick device | `maestro --device=<id> test .maestro/` | same |
| Pass variables | `maestro test -e NAME=value flow.yaml` | `flows/flow-control-and-logic/parameters-and-constants.md` |
| Filter by tag | `maestro test --include-tags=smoke .maestro/` | `flows/workspace-management/test-discovery-and-tags.md` |
| Watch mode | `maestro test -c flow.yaml` | `maestro-cli/maestro-cli-commands-and-options.md` |
| JUnit report | `maestro test --format junit --output report.xml .maestro/` | `flows/workspace-management/test-reports-and-artifacts.md` |
| HTML report | `maestro test --format html-detailed --output report.html .maestro/` | `maestro test --help` (2.14.0) |
| Artifact folder | `maestro test --test-output-dir=build/maestro .maestro/` | same |
| All artifacts in one path | `maestro test --debug-output=build/maestro --flatten-debug-output .maestro/` | `maestro test --help` (2.14.0) |
| Pick platform | `maestro test --platform=ios .maestro/` | `maestro test --help` (2.14.0) |
| Start a device by model, OS, language | `maestro start-device --platform=ios --device-model=iPhone-17 --device-os=iOS-26-2 --device-locale=de_DE` | `maestro start-device --help` (2.14.0) |
| Record a video | `maestro record flow.yaml out.mp4` | `maestro record --help` (2.14.0) |
| MCP server for agents | `maestro mcp` | `maestro mcp` usage (2.14.0) |
| View hierarchy | `maestro hierarchy` (`--compact` for CSV) | `maestro-cli/README.md`, CLI `PrintHierarchyCommand.kt` |
| Validate syntax | `maestro check-syntax a.yaml b.yaml` (`--format=JSON`, `-` for stdin) | CLI `CheckSyntaxCommand.kt`, `maestro check-syntax` usage (2.14.0) |
