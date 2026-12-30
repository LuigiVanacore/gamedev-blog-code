# Godot 4 Autoloads: What Deserves to Be Global?

Code for the article [Godot 4 Autoloads: What Deserves to Be Global?](https://luigivanacore.com/godot/autoloads-event-bus-godot-4/).

A small farm with four autoloads, in `core`: an event bus, a clock that anything can hold, a fade
between maps, and the coins of the player. `First` and `Second`, in the project settings, are only
there for the checks on the order.

```sh
godot --headless --path . --import
godot --path .                                              # play
godot --headless --path . res://verify.tscn                 # how autoloads behave
godot --headless --path . res://checks/play_test.tscn       # plays the farm by its buttons
```

Tested with Godot 4.7.2 and 4.8.
