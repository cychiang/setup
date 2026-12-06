---
title: Web apps with Playwright and TDD
linkTitle: Web apps
description: Test-first development and browser automation for a web app.
weight: 20
---

```sh
setup init --bundles base,tdd,playwright
```

The agent gets:

- `test-driven-development` from `obra/superpowers` (MIT). Write a failing test, watch it fail, then write the least code that passes.
- `playwright-cli`, Microsoft's official agent skill for browser automation and Playwright tests (Apache-2.0). It matches `@playwright/cli` 0.1.25.

## With pstack instead of tdd

```sh
setup init --bundles base,pstack,playwright
```

`pstack` brings its own `tdd` skill, along with engineering principles and writing rules.
See [pstack working style]({{< relref "pstack" >}}).

{{< build-locally bundles="base,tdd,playwright" >}}
