class_name StateMachine
extends Node
##
## Node-based finite state machine. Add State children, set initial_state,
## and forward _process / _physics_process / _unhandled_input to it.
##

signal state_changed(from: StringName, to: StringName)

@export var initial_state: State

var current: State = null

var _states: Dictionary = {}


func _ready() -> void:
	for child in get_children():
		if child is State:
			var s := child as State
			_states[StringName(s.name)] = s
			s.owner_node = get_parent()
			s.transitioned.connect(_on_state_transitioned)

	var start: State = initial_state
	if start == null and not _states.is_empty():
		start = _states.values()[0]

	if start != null:
		current = start
		current.enter(&"")


func transition_to(to: StringName) -> void:
	if not _states.has(to):
		push_error("StateMachine: no state named '%s'" % to)
		return
	if current != null and StringName(current.name) == to:
		return

	var from := StringName(current.name) if current != null else &""
	if current != null:
		current.exit()

	current = _states[to]
	current.enter(from)
	state_changed.emit(from, to)


func _on_state_transitioned(to: StringName) -> void:
	transition_to(to)


func _process(delta: float) -> void:
	if current != null:
		current.update(delta)


func _physics_process(delta: float) -> void:
	if current != null:
		current.physics_update(delta)


func _unhandled_input(event: InputEvent) -> void:
	if current != null:
		current.handle_input(event)
