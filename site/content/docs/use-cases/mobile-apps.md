---
title: Mobile apps with Maestro
linkTitle: Mobile apps
description: End-to-end tests for iOS and Android apps, plus test-driven development.
weight: 30
---

```sh
setup init --bundles base,tdd,mobile-testing
```

The agent gets:

- `maestro`, for end-to-end tests of iOS and Android apps with the Maestro CLI. It covers YAML flows, stable selectors, waits without sleeps, running on devices and in CI, and debugging failed runs. It was written from the Maestro docs (Apache-2.0) and checked against Maestro 2.14.0.
- `app-store-media`, for App Store screenshots and preview videos. It captures the real app from a separate entry point with fixed data, on simulators created for the run and deleted afterwards, with a pinned status bar. Its checker fails on a wrong size, an alpha channel, a missing or extra file, or a preview with the wrong length, frame rate or codec. It links Apple's specification pages instead of copying their numbers.
- `test-driven-development` from `obra/superpowers` (MIT).

Maestro works the same for native, React Native and Flutter apps.

The bundle adds rules to AGENTS.md: a test run that runs no flows fails, it does not pass, and nothing is uploaded or tagged without the user's confirmation. For projects that run the tests only on a developer's machine, the skill ships `scripts/run-local.sh`. Copy it into the project to get one command that ends in `PASS:` or `FAIL:` and fails when an expected flow did not run.

Before a release, `scripts/verify-pass.sh ios android` checks that the flows passed on exactly the commit being released, on each platform. It fails on another commit, on uncommitted changes, and when an expected flow is not in the record.
