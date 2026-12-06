---
title: Godot games
description: Godot engine skills, game design skills, and one skill per genre.
weight: 40
---

```sh
setup init --bundles base,godot,game-design,platformer
```

Pick the genre bundle that matches the game: `platformer`, `rpg`, `roguelike` or `puzzle`.
Add more than one if the game mixes genres.

The agent gets skills from `gamedev-skills/awesome-gamedev-agent-skills` (Apache-2.0):

- **`godot`**, 16 Godot 4.7 skills: GDScript, scenes, signals, resources, physics, 2D movement, tilemaps, 3D, animation, UI, audio, shaders, export, headless tests, C# and multiplayer.
- **`game-design`**, 9 engine-neutral skills: game feel, level design, cameras, AI, procedural generation, saves, dialogue, game UI and input.
- **One genre skill.** For example, `platformer` covers jump feel, wall jumps, hazards, checkpoints and one-way platforms.

To skip an engine skill you do not need, list it under `disable` in `setup.yaml`, for example `disable: [godot/skills/godot-csharp]`.

{{< build-locally bundles="base,godot,game-design,platformer" >}}
