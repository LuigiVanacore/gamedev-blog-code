# State Machines in Godot 4 Without a Plugin

Code for the article [State Machines in Godot 4 Without a Plugin](https://luigivanacore.com/godot/state-machines-godot-4/).

Two scripts in `fsm`, ready to copy into a project, and a test that runs without a window.

```sh
godot --headless --path . --import
godot --headless --path . --script res://fsm_test.gd
```

The import is needed once, so that Godot finds the classes.

Tested with Godot 4.7.2.
