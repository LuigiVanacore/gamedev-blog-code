extends SceneTree
##
## Exercises the state machine headlessly and asserts the transition sequence.
##   godot --headless --path . --script res://fsm_test.gd
##

var log_lines: Array[String] = []
var failures: int = 0


class IdleState extends State:
	var ticks: int = 0

	func enter(previous: StringName) -> void:
		(owner_node as Recorder).log_event("Idle.enter (from %s)" % [previous if previous != &"" else "nothing"])

	func exit() -> void:
		(owner_node as Recorder).log_event("Idle.exit")

	func update(_delta: float) -> void:
		ticks += 1
		if ticks >= 2:
			ticks = 0
			transitioned.emit(&"Run")


class RunState extends State:
	func enter(previous: StringName) -> void:
		(owner_node as Recorder).log_event("Run.enter (from %s)" % previous)

	func exit() -> void:
		(owner_node as Recorder).log_event("Run.exit")

	func update(_delta: float) -> void:
		transitioned.emit(&"Jump")


class JumpState extends State:
	func enter(previous: StringName) -> void:
		(owner_node as Recorder).log_event("Jump.enter (from %s)" % previous)

	func exit() -> void:
		(owner_node as Recorder).log_event("Jump.exit")

	func update(_delta: float) -> void:
		transitioned.emit(&"Idle")


class Recorder extends Node:
	var events: Array[String] = []

	func log_event(text: String) -> void:
		events.append(text)


func _initialize() -> void:
	print("Godot %s — state machine test" % Engine.get_version_info().string)

	# Built detached from the tree on purpose: inside _initialize() the scene
	# tree is not iterating, so Godot would fire _ready() late and double up.
	var player := Recorder.new()
	player.name = "Player"

	var machine := StateMachine.new()
	machine.name = "StateMachine"

	var idle := IdleState.new()
	idle.name = "Idle"
	var run := RunState.new()
	run.name = "Run"
	var jump := JumpState.new()
	jump.name = "Jump"

	machine.add_child(idle)
	machine.add_child(run)
	machine.add_child(jump)
	machine.initial_state = idle

	player.add_child(machine)

	# In a real scene _ready() fires automatically when the node enters the
	# tree. Inside SceneTree._initialize() the tree is not iterating yet, so we
	# trigger it by hand.
	if machine.current == null:
		machine._ready()

	machine.state_changed.connect(func(from: StringName, to: StringName) -> void:
		player.log_event("  → state_changed %s -> %s" % [from if from != &"" else "(none)", to]))

	# Drive six frames by hand.
	for i in 6:
		machine._process(0.016)

	print("")
	for e in player.events:
		print("  ", e)

	print("")
	_expect(player.events[0].begins_with("Idle.enter"), "starts in Idle")
	_expect(player.events.any(func(e): return e.begins_with("Run.enter")), "reaches Run")
	_expect(player.events.any(func(e): return e.begins_with("Jump.enter")), "reaches Jump")
	_expect(_count_prefix(player.events, "Idle.enter") >= 2, "cycles back to Idle")

	# enter/exit must balance for every state except the one currently active,
	# which has entered but not yet exited.
	var active := StringName(machine.current.name)
	for s in ["Idle", "Run", "Jump"]:
		var enters := _count_prefix(player.events, s + ".enter")
		var exits := _count_prefix(player.events, s + ".exit")
		var expected := enters - (1 if StringName(s) == active else 0)
		_expect(exits == expected,
				"%s balanced: %d enter / %d exit (active: %s)" % [s, enters, exits, active])

	print("")
	if failures == 0:
		print("ALL ASSERTIONS PASSED")
	else:
		print("%d ASSERTION(S) FAILED" % failures)
	quit(1 if failures > 0 else 0)


func _count_prefix(events: Array[String], prefix: String) -> int:
	var n := 0
	for e in events:
		if e.begins_with(prefix):
			n += 1
	return n


func _expect(condition: bool, label: String) -> void:
	if condition:
		print("  PASS  ", label)
	else:
		print("  FAIL  ", label)
		failures += 1
