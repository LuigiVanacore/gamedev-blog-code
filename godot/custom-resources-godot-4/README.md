# Custom Resources in Godot 4 Without Shared-State Bugs

Code for the article [Custom Resources in Godot 4 Without Shared-State Bugs](https://luigivanacore.com/godot/custom-resources-godot-4/).

Species and moves as resources, monsters as small objects, a room that draws them, a sword that
the player upgrades, a preview that follows a resource in the editor, and the checks on what is
shared.

```sh
godot --headless --path . --import
godot --path .                                          # the room
godot --headless --path . res://verify.tscn             # the checks
godot --headless --path . --script res://measure.gd     # time and memory of the copies
```

`art/draw_monsters.gd` draws the two pictures again.

The checks print errors about `needs_level.gd` on purpose.

Tested with Godot 4.7.2 and 4.8.
