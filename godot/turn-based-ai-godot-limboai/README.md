# Turn-Based Enemy AI in Godot with LimboAI

Code for the article [Turn-Based Enemy AI in Godot with LimboAI](https://luigivanacore.com/godot/turn-based-ai-godot-limboai/).

Three behavior trees that choose a command once per turn, and a simulation that lets them fight.

Needs the [LimboAI](https://github.com/limbonaut/limboai/releases) extension in
`addons/limboai`. Tested with Godot 4.7.2 and LimboAI 1.8.1.

```sh
godot --headless --path . --import
godot --headless --path . --script res://battle/simulate.gd
```

```
easy   beats easy   49.8%
normal beats easy   69.6%
hard   beats easy   85.0%
hard   beats normal 67.3%
```

`build_trees.gd` creates the three tree files again.
