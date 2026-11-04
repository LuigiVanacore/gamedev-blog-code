extends SceneTree
## The same guard with three behavior trees.
##   godot --headless --path . --script res://guard/compare.gd

const TICKS := 100
const SEEN := 10
const LOST := 80


func _init() -> void:
	_run.call_deferred()


func _run() -> void:
	print("Player in sight from tick %d to tick %d" % [SEEN, LOST - 1])
	for file: String in ["guard_plain", "guard_half", "guard_dynamic"]:
		var guard := Guard.new()
		root.add_child(guard)
		var tree: BehaviorTree = load("res://ai/trees/%s.tres" % file)
		var instance := tree.instantiate(guard, Blackboard.new(), guard, guard)
		_simulate(guard, instance.update, file)
	quit()


func _simulate(guard: Guard, update: Callable, label: String) -> void:
	for tick in TICKS:
		guard.sees_player = tick >= SEEN and tick < LOST
		update.call(1.0 / 60.0)
	print("%-14s chases from tick %d to tick %d" % [
			label, guard.log.find("chase"), guard.log.rfind("chase")])
	guard.free()
