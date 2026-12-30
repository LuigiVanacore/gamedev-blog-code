# LimboAI: State Machine or Behavior Tree?

Code for the article [LimboAI: State Machine or Behavior Tree?](https://luigivanacore.com/godot/limboai-state-machine-or-behavior-tree/).

A guard that must react when it sees the player and stop when it loses them, the same guard
with four behaviors, and a boss with two phases.

Needs the [LimboAI](https://github.com/limbonaut/limboai/releases) extension in
`addons/limboai`. Tested with Godot 4.7.2 and LimboAI 1.8.1, and with
Godot 4.8 and LimboAI 1.9.0.

```sh
godot --headless --path . --import
godot --headless --path . --script res://guard/compare.gd
godot --headless --path . --script res://guard/four.gd
godot --headless --fixed-fps 60 --path . --script res://boss/fight.gd
```

The first script prints:

```
Player in sight from tick 10 to tick 79
guard_plain    chases from tick 60 to tick 99
guard_half     chases from tick 10 to tick 99
guard_dynamic  chases from tick 10 to tick 79
LimboHSM       chases from tick 11 to tick 80
```

`build_trees.gd` creates the tree files again.
