# LimboAI in Godot 4: Your First Behavior Tree

Code for the article [LimboAI in Godot 4: Your First Behavior Tree](https://luigivanacore.com/godot/limboai-first-behavior-tree/).

A villager that waits, picks a free cell and walks to it.

Needs the [LimboAI](https://github.com/limbonaut/limboai/releases) extension in
`addons/limboai`. Tested with Godot 4.7.2 and LimboAI 1.8.1.

```sh
godot --headless --path . --import
godot --path .
godot --headless --fixed-fps 60 --path . --script res://wander/trace.gd
```

The last command prints which task is running. `build_trees.gd` creates the tree file again.
