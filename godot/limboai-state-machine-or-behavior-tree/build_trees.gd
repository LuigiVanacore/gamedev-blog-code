extends SceneTree
## Builds the behavior trees of this example. You can also build them by hand in the
## LimboAI editor: this script only makes them easy to reproduce.
##   godot --headless --path . --script res://build_trees.gd


func _init() -> void:
	_run.call_deferred()


func _run() -> void:
	_save("guard_plain", _guard(BTSelector.new(), BTSequence.new()))
	_save("guard_half", _guard(BTDynamicSelector.new(), BTSequence.new()))
	_save("guard_dynamic", _guard(BTDynamicSelector.new(), BTDynamicSequence.new()))
	_save("guard_four", _add(BTDynamicSelector.new(), [
		_add(BTDynamicSequence.new(), [
			_task("guard/sees_player"), _task("guard/is_hurt"),
			_task("guard/act", {"what": "flee"})]),
		_add(BTDynamicSequence.new(), [
			_task("guard/sees_player"), _task("guard/act", {"what": "chase"})]),
		_add(BTSequence.new(), [
			_task("guard/is_hurt"), _task("guard/heal")]),
		_task("guard/act", {"what": "patrol", "ticks": Guard.PATROL_TICKS})]))
	_save("boss_phase_one", _add(BTDynamicSelector.new(), [
		_task("boss/health_below", {"ratio": 0.5}), _forever("sword")]))
	_save("boss_phase_two", _add(BTDynamicSelector.new(), [
		_task("boss/health_below", {"ratio": 0.0}), _forever("fire")]))
	quit()


## Attacks, waits half a second, and starts again.
func _forever(attack: String) -> BTTask:
	var wait := BTWait.new()
	wait.duration = 0.5
	var again := BTRepeat.new()
	again.forever = true
	return _add(again, [_add(BTSequence.new(), [
		_task("boss/attack", {"what": attack}), wait])])


func _guard(root_task: BTTask, attack: BTTask) -> BTTask:
	return _add(root_task, [
		_add(attack, [
			_task("guard/sees_player"), _task("guard/act", {"what": "chase"})]),
		_task("guard/act", {"what": "patrol", "ticks": Guard.PATROL_TICKS})])


func _task(path: String, values := {}) -> BTTask:
	var task: BTTask = (load("res://ai/tasks/%s.gd" % path) as GDScript).new()
	for property: String in values:
		task.set(property, values[property])
	return task


func _add(parent: BTTask, children: Array[BTTask]) -> BTTask:
	for child in children:
		parent.add_child(child)
	return parent


func _save(file: String, root_task: BTTask) -> void:
	var tree := BehaviorTree.new()
	tree.set_root_task(root_task)
	print("%s %s" % [error_string(ResourceSaver.save(tree, "res://ai/trees/%s.tres" % file)), file])
