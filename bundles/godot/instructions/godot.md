## Godot

- The `godot-*` skills target Godot 4.8. Check the engine with `godot --headless --version` and use Godot 4 APIs only.
- Before you change a scene, script or resource, read the `godot-*` skill for that system.
- After a change, run `godot --headless --path . --import` and the tests, as the `godot-gdscript-headless-testing` skill describes.
- If a skill tells you to write `override.cfg` and the project already has one, back it up first and restore it afterwards. Delete only an `override.cfg` you created.
- Report only behaviour you ran and saw. Say which device, input or platform checks you could not run yourself.
