# Turn-Based Enemy AI in Godot with LimboAI

Code for the article [Turn-Based Enemy AI in Godot with LimboAI](https://luigivanacore.com/godot/turn-based-ai-godot-limboai/).

A small battle against an enemy whose behavior tree runs once per turn, four trees to choose from,
and a simulation that lets them fight.

Needs the [LimboAI](https://github.com/limbonaut/limboai/releases) extension in
`addons/limboai`. Tested with Godot 4.7.2 and LimboAI 1.8.1, and with Godot 4.8 and LimboAI 1.9.0.

```sh
godot --headless --path . --import
godot --path .                                                  # play
godot --headless --path . --script res://battle/simulate.gd     # who wins, and what a choice costs
godot --headless --path . --script res://battle/margins.gd      # how many battles are enough
godot --headless --path . --script res://battle/checks.gd
```

```
easy   beats easy   49.8%
normal beats easy   69.6%
hard   beats easy   85.0%
hard   beats normal 67.3%
proud  beats easy   80.1%
proud  beats normal 59.5%
proud  beats hard   39.1%
score  beats normal 67.3%
score  beats hard   50.4%
```

To change the enemy, select `Arena` in `battle/arena.tscn` and put another file from `ai/trees` in
**Enemy Tree**. `build_trees.gd` creates the four files again, and `art/draw_fighters.gd` the pictures.
