extends Node
## Plays the level with simulated keys and checks that both characters pass
## through the same states on the same tick.
##   godot --headless --path . res://level/play_test.tscn

const MODES: Array[StringName] = [&"Idle", &"Run", &"Jump", &"Fall"]

var failures := 0


func _ready() -> void:
	var level: Node = (load("res://level/level.tscn") as PackedScene).instantiate()
	add_child(level)
	var with_enum: CharacterBody2D = level.get_node(^"EnumPlayer")
	var with_nodes: Player = level.get_node(^"Player")
	var machine: StateMachine = with_nodes.get_node(^"StateMachine")

	# From the same place, or one of them would fall off the ledge first.
	with_enum.position = with_nodes.position

	var seen: Array[StringName] = []
	var different := 0
	for tick in 220:
		match tick:
			20: Input.action_press("right")
			40: Input.action_press("jump")
			42: Input.action_release("jump")
			160: Input.action_release("right")
		await get_tree().physics_frame
		var by_enum := MODES[with_enum.mode]
		var by_nodes := StringName(machine.current.name)
		if by_enum != by_nodes:
			different += 1
		if seen.is_empty() or seen.back() != by_nodes:
			seen.append(by_nodes)
			print("  tick %3d  %-4s  y %d" % [tick, by_nodes, with_nodes.position.y])
	_expect(seen == [&"Fall", &"Idle", &"Run", &"Jump", &"Fall", &"Run", &"Idle"], "states in the expected order")
	_expect(different == 0, "the two versions always agree (%d ticks apart)" % different)
	_expect(with_enum.position.is_equal_approx(with_nodes.position), "and end in the same place")
	get_tree().quit(1 if failures > 0 else 0)


func _expect(condition: bool, label: String) -> void:
	print("  %s  %s" % ["PASS" if condition else "FAIL", label])
	if not condition:
		failures += 1
