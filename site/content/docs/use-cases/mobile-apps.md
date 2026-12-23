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
- `test-driven-development` from `obra/superpowers` (MIT).

Maestro works the same for native, React Native and Flutter apps.

The bundle adds one rule to AGENTS.md: a test run that runs no flows fails, it does not pass. For projects that run the tests only on a developer's machine, the skill ships `scripts/run-local.sh`. Copy it into the project to get one command that ends in `PASS:` or `FAIL:` and fails when an expected flow did not run.
