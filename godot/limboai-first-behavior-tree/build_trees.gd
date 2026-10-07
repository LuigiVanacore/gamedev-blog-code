extends SceneTree
## Builds the behavior tree of this example. You can also build it by hand in the
## LimboAI editor: this script only makes it easy to reproduce.
##   godot --headless --path . --script res://build_trees.gd


func _init() -> void:
	_run.call_deferred()


func _run() -> void:
	var wait := BTRandomWait.new()
	wait.min_duration = 1.0
	wait.max_duration = 3.0
	_save("wander", _add(BTSequence.new(), [
		wait, _task("wander/pick_free_cell"), _task("wander/walk_to_cell")]))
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
