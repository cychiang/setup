---
title: setup
description: Project-scoped, versioned skill bundles for Claude Code, Codex and Cursor.
---

{{< blocks/cover title="setup" height="auto" color="dark" >}}
<p class="lead hero-purpose">Project-scoped, versioned skill bundles for Claude Code, Codex and Cursor.</p>
<div class="hero-buttons">
<a class="btn btn-lg btn-primary" href="{{< relref "docs/getting-started" >}}">Get started</a>
<a class="btn btn-lg btn-outline-light" href="https://github.com/cychiang/setup"><i class="fab fa-github pe-1"></i> GitHub</a>
</div>
<div class="quickstart">
<h2 class="quickstart-heading">Quickstart</h2>
<p class="quickstart-subtitle">Install the binary, then give a project its skills in one command.</p>
{{< highlight sh "noClasses=true,style=github-dark" >}}
# install the setup binary into ~/.local/bin
curl -fsSL https://raw.githubusercontent.com/cychiang/setup/main/install.sh | sh

# in your project: install bundles, then confirm nothing drifted
cd my-project
setup init --bundles base,finance,pdf-reports
setup check   # prints "ok"
{{< /highlight >}}
<p class="quickstart-note">Experimental. Commands, file formats and bundle contents may change without notice. Review any skill before an agent uses it.</p>
</div>
{{< /blocks/cover >}}

{{% blocks/lead color="primary" %}}
<p class="purpose">setup gives every coding agent in a project the same skills and instructions.
They are pinned to exact versions and committed with the code, so a fresh clone or a cloud sandbox works with no install step.</p>
{{% /blocks/lead %}}

{{% blocks/section color="white" type="container" %}}
## How it works

You build bundles of skills once, release them as checksummed archives, and install any mix of them into a project.
The project then holds real files that Claude Code, Codex and Cursor read directly.

```mermaid
flowchart TD
  subgraph build["Build mode, in the catalog repo"]
    up["Third-party skill repos<br/>pinned to one commit"]
    own["Your own skills"]
    bun["Bundles<br/>base, domain and type layers"]
    gate{"bundle check<br/>security gate"}
    up --> bun
    own --> bun
    bun --> gate
  end
  arc[("Release archive<br/>tar.gz + sha256")]
  subgraph proj["Init mode, in any project"]
    cli["setup init --bundles ..."]
    files["Committed files<br/>skills, AGENTS.md, CLAUDE.md,<br/>setup.yaml, setup.lock"]
    cli --> files
  end
  gate -- "bundle release" --> arc
  arc -- "download and verify" --> cli
  files --> cc["Claude Code"]
  files --> cx["Codex"]
  files --> cu["Cursor"]
```

Build mode turns skills into a checksummed release archive, and init mode installs that archive into a project for three agents.
{.diagram-caption}

[Read the overview]({{< relref "docs/overview" >}}) for the full picture.
{{% /blocks/section %}}

{{% blocks/section color="light" type="container" %}}
## Use cases

Pick the bundles that match the project. Each card links to the exact `setup init` line and what the agent gets.

<div class="use-cases-grid">
  <a class="use-case-card" href="{{< relref "docs/use-cases/reports" >}}">
    <p class="label">Finance and data</p>
    <p class="title">Reports with charts</p>
    <p class="description">Collect data with recorded sources, analyze it, and produce a PDF report with cited sources and honest charts.</p>
  </a>
  <a class="use-case-card" href="{{< relref "docs/use-cases/web-apps" >}}">
    <p class="label">Web</p>
    <p class="title">Web apps with Playwright and TDD</p>
    <p class="description">Test-first development and browser automation with Microsoft's official Playwright agent skill.</p>
  </a>
  <a class="use-case-card" href="{{< relref "docs/use-cases/mobile-apps" >}}">
    <p class="label">Mobile</p>
    <p class="title">Mobile apps with Maestro</p>
    <p class="description">End-to-end tests for iOS and Android apps with the Maestro CLI, plus test-driven development.</p>
  </a>
  <a class="use-case-card" href="{{< relref "docs/use-cases/godot-games" >}}">
    <p class="label">Games</p>
    <p class="title">Godot games</p>
    <p class="description">Godot 4.7 engine skills, engine-neutral game design, and one genre skill for the game you are making.</p>
  </a>
  <a class="use-case-card" href="{{< relref "docs/use-cases/pstack" >}}">
    <p class="label">Working style</p>
    <p class="title">pstack principles</p>
    <p class="description">Engineering principles, prose without AI tells, technical-writing rules and TDD, read at named moments.</p>
  </a>
</div>
{{% /blocks/section %}}

{{< blocks/section color="dark" type="row" >}}
{{% blocks/feature icon="fa-solid fa-folder-tree" title="Scoped to the project" %}}
Skills live in the repo, not in your home directory. setup never writes to user scope, so projects cannot affect each other.
{{% /blocks/feature %}}
{{% blocks/feature icon="fa-solid fa-lock" title="Pinned and reproducible" %}}
Every bundle version and every generated file is recorded in `setup.lock`. `setup check` fails in CI when anything drifts.
{{% /blocks/feature %}}
{{% blocks/feature icon="fa-solid fa-code-branch" title="One source, three agents" %}}
One copy of each skill and one block of instructions serve Claude Code, Codex and Cursor.
{{% /blocks/feature %}}
{{< /blocks/section >}}
