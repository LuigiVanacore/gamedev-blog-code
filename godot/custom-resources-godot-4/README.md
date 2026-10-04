# Custom Resources in Godot 4 Without Shared-State Bugs

Code for the article [Custom Resources in Godot 4 Without Shared-State Bugs](https://luigivanacore.com/godot/custom-resources-godot-4/).

Species and moves as resources, monsters as small objects, and 18 checks on what is shared.

```sh
godot --headless --path . --import
godot --headless --path .
godot --headless --path . --script res://measure.gd
```

The checks print errors about `needs_level.gd` on purpose.

Tested with Godot 4.7.2.
