# Signals vs Direct Calls in Godot 4: A Decision Rule

Code for the article [Signals vs Direct Calls in Godot 4: A Decision Rule](https://luigivanacore.com/godot/signals-vs-direct-calls-godot-4/).

The same small arena twice: `calls` uses only direct calls, `arena` follows the rule of the
article. Hit the slimes with Space.

```sh
godot --headless --path . --import
godot --path .
godot --headless --path . res://arena/arena_test.tscn
godot --headless --path . res://verify.tscn
godot --headless --path . res://calls/alone.tscn
```

- `arena_test.tscn` checks both arenas, `bind`, `await` and deferred connections.
- `verify.tscn` checks wrong types, double connections, one-shot connections, freed listeners
  and order.
- `alone.tscn` puts the enemy with calls in another scene, and shows how it fails.

Some errors in the output are expected, and the checks say which. The cost of a signal is
measured in [`does-static-typing-make-gdscript-faster`](../does-static-typing-make-gdscript-faster/).

Tested with Godot 4.7.2 and 4.8.
