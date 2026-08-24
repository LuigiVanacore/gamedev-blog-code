# Signals vs Direct Calls in Godot 4: A Decision Rule

Code for the article [Signals vs Direct Calls in Godot 4: A Decision Rule](https://luigivanacore.com/godot/signals-vs-direct-calls-godot-4/).

Checks for what the article says about connections: wrong types, the same method or the same
lambda connected twice, one-shot connections, freed listeners and order.

```sh
godot --headless --path .
```

Two errors in the output are expected. The cost of a signal is measured in
[`does-static-typing-make-gdscript-faster`](../does-static-typing-make-gdscript-faster/).

Tested with Godot 4.7.2.
