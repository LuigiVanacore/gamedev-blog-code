class_name StateMachine
extends Node
##
## Node-based finite state machine. Add State children, set initial_state,
## and it calls update() on the current state in every frame.
##


@export var initial_state: State

var current: State = null

var _states: Dictionary = {}


func _ready() -> void:
	for child in get_children():
		if child is State:
			var s := child as State
			_states[StringName(s.name)] = s
			s.owner_node = get_parent()

	var start: State = initial_state
	if start == null and not _states.is_empty():
		start = _states.values()[0]

	if start != null:
		current = start
		current.enter(&"")


func _process(delta: float) -> void:
	if current != null:
		current.update(delta)
