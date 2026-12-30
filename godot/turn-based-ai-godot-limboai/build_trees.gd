extends SceneTree
## Builds the behavior trees of this example. You can also build them by hand in the
## LimboAI editor: this script only makes them easy to reproduce.
##   godot --headless --path . --script res://build_trees.gd


func _init() -> void:
	_run.call_deferred()


func _run() -> void:
	_save("easy", _task("battle/random_move"))
	_save("normal", _add(BTSelector.new(), [
		_add(BTSequence.new(), [_task("battle/chance"), _task("battle/strongest_move")]),
		_task("battle/random_move")]))
	_save("hard", _add(BTSelector.new(), [
		_task("battle/finishing_move"),
		_add(BTSequence.new(), [_task("battle/hp_below"), _task("battle/use_potion")]),
		_task("battle/strongest_move")]))
	# Plays with you while it is healthy, then fights like hard.
	var hurt := _task("battle/hp_below")
	hurt.set(&"ratio", 0.6)
	_save("proud", _add(BTSelector.new(), [
		_add(BTSequence.new(), [_add(BTInvert.new(), [hurt]), _task("battle/random_move")]),
		_task("battle/finishing_move"),
		_add(BTSequence.new(), [_task("battle/hp_below"), _task("battle/use_potion")]),
		_task("battle/strongest_move")]))
	quit()


func _task(path: String) -> BTTask:
	return (load("res://ai/tasks/%s.gd" % path) as GDScript).new()


func _add(parent: BTTask, children: Array[BTTask]) -> BTTask:
	for child in children:
		parent.add_child(child)
	return parent


func _save(file: String, root_task: BTTask) -> void:
	var tree := BehaviorTree.new()
	tree.set_root_task(root_task)
	print("%s %s" % [error_string(ResourceSaver.save(tree, "res://ai/trees/%s.tres" % file)), file])
