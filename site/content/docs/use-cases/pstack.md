---
title: pstack working style
linkTitle: pstack
description: Engineering principles, prose without AI tells, technical-writing rules and TDD.
weight: 50
---

```sh
setup init --bundles base,pstack
```

Add it to any other set, for example `base,pstack,playwright` for a web app.

The agent gets 29 skills from `backnotprop/pstack` (MIT):

- the 24 `principle-*` skills, such as `principle-laziness-protocol` and `principle-prove-it-works`
- `unslop`, which cuts AI tells from writing
- `technical-writing`
- `tdd`
- `benchmark-checklist`, for vetting a measured number before you report it
- `typescript-best-practices`

These skills do not load on their own.
The bundle's `AGENTS.md` block names when to read each one, for example the core principles before the first edit and `unslop` before writing a doc.

`pstack` brings its own `tdd` skill. Use the `tdd` bundle instead when you do not want pstack.

{{< build-locally bundles="base,pstack" >}}
