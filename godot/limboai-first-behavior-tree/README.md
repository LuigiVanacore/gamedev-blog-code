# LimboAI in Godot 4: Your First Behavior Tree

Code for the article [LimboAI in Godot 4: Your First Behavior Tree](https://luigivanacore.com/godot/limboai-first-behavior-tree/).

Three villagers that wait, pick a free cell, walk to it, and look at the player who comes
close. Move the player with the arrow keys.

Needs the [LimboAI](https://github.com/limbonaut/limboai/releases) extension in
`addons/limboai`. Tested with Godot 4.7.2 and LimboAI 1.8.1, and with Godot 4.8 and LimboAI 1.9.0.

```sh
godot --headless --path . --import
godot --path .
godot --headless --fixed-fps 60 --path . --script res://checks/trace.gd
godot --headless --fixed-fps 60 --path . res://checks/town_test.tscn
```

- `checks/trace.gd` prints which task is running.
- `checks/town_test.tscn` checks the town, the reaction to the player, a villager closed in by
  walls, and the walk on a navigation mesh.
- `navigation/yard.tscn` is the version without a grid.

`build_trees.gd` creates the tree files again.
