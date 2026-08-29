class_name StateMachine
extends Node
##
## Node-based finite state machine. Add State children, set initial_state,
## and forward _process / _physics_process / _unhandled_input to it.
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


func _physics_process(delta: float) -> void:
	if current != null:
		current.physics_update(delta)


func _unhandled_input(event: InputEvent) -> void:
	if current != null:
		current.handle_input(event)
