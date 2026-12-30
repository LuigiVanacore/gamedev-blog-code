extends SceneTree
## A guard with four behaviors, as a behavior tree and as a state machine.
##   godot --headless --path . --script res://guard/four.gd

const TICKS := 200


func _init() -> void:
	_run.call_deferred()


func _run() -> void:
	print("In sight from tick 10 to 89, wounded at tick 50")
	var guard := Guard.new()
	root.add_child(guard)
	var tree: BehaviorTree = load("res://ai/trees/guard_four.tres")
	_play(guard, tree.instantiate(guard, Blackboard.new(), guard, guard).update, "tree")
	guard = Guard.new()
	root.add_child(guard)
	_play(guard, _create_hsm(guard).update, "states")
	_edge_of_sight()
	quit()


func _create_hsm(guard: Guard) -> LimboHSM:
	var hsm := LimboHSM.new()
	var patrol := LimboState.new().named("Patrol").call_on_update(func(_delta: float) -> void:
		guard.act("patrol")
		if guard.sees_player:
			hsm.dispatch(&"flee" if guard.is_hurt() else &"chase")
		elif guard.is_hurt():
			hsm.dispatch(&"heal"))
	var chase := LimboState.new().named("Chase").call_on_update(func(_delta: float) -> void:
		guard.act("chase")
		if not guard.sees_player:
			hsm.dispatch(&"heal" if guard.is_hurt() else &"patrol")
		elif guard.is_hurt():
			hsm.dispatch(&"flee"))
	var flee := LimboState.new().named("Flee").call_on_update(func(_delta: float) -> void:
		guard.act("flee")
		if not guard.sees_player:
			hsm.dispatch(&"heal" if guard.is_hurt() else &"patrol")
		elif not guard.is_hurt():
			hsm.dispatch(&"chase"))
	var heal := LimboState.new().named("Heal").call_on_update(func(_delta: float) -> void:
		guard.act("heal")
		if guard.sees_player:
			hsm.dispatch(&"flee" if guard.is_hurt() else &"chase")
		elif guard.health == Guard.MAX_HEALTH:
			hsm.dispatch(&"patrol"))

	var states: Dictionary[StringName, LimboState] = {
		&"patrol": patrol, &"chase": chase, &"flee": flee, &"heal": heal,
	}
	for state: LimboState in states.values():
		hsm.add_child(state)
	for event in states:
		for from: LimboState in states.values():
			if from != states[event]:
				hsm.add_transition(from, states[event], event)
	guard.add_child(hsm)
	hsm.update_mode = LimboHSM.MANUAL
	hsm.initialize(guard)
	hsm.set_active(true)
	return hsm


func _play(guard: Guard, update: Callable, label: String) -> void:
	for tick in TICKS:
		guard.sees_player = tick >= 10 and tick < 90
		if tick == 50:
			guard.health = 20
		update.call(1.0 / 60.0)
	var parts: Array[String] = []
	for tick in TICKS:
		if tick == 0 or guard.log[tick] != guard.log[tick - 1]:
			parts.append("%s %d" % [guard.log[tick], tick])
	print("%-7s %s" % [label, "  ".join(parts)])
	guard.free()


## The player stands near the limit and moves a little, for ten seconds.
func _edge_of_sight() -> void:
	var guard := Guard.new()
	var one_limit := 0
	var two_limits := 0
	var before := false
	for tick in 600:
		var distance := 100.0 + 3.0 * sin(tick * 0.2)
		var seen := distance < Guard.SEE_AT
		one_limit += int(tick > 0 and seen != before)
		before = seen
		var saw := guard.sees_player
		guard.look(distance)
		two_limits += int(guard.sees_player != saw)
	print("Changes of mind at the edge of sight: %d with one limit, %d with two" % [one_limit, two_limits])
	guard.free()
