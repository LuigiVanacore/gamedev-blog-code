# State Machines in Godot 4 Without a Plugin

Code for the article [State Machines in Godot 4 Without a Plugin](https://luigivanacore.com/godot/state-machines-godot-4/).

The same character twice: `character/enum_player.gd` with an enum and a `match`, and
`character/player.tscn` with one node for each state. The two scripts in `fsm` can be
copied into any project.

```sh
godot --headless --path . --import
godot --path .
godot --headless --path . --script res://fsm_test.gd
godot --headless --path . res://level/play_test.tscn
```

The import is needed once, so that Godot finds the classes. Move with the arrows or A and D,
and jump with Space. Both characters follow the same keys.

- `fsm_test.gd` checks the machine with fake states.
- `level/play_test.tscn` plays the level with simulated keys, and checks that the two versions
  are in the same state at every tick.

Tested with Godot 4.7.2 and 4.8.
