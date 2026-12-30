extends Label
## Shows the active state above the character. Development only.

@export var machine: StateMachine


func _ready() -> void:
	machine.state_changed.connect(_on_state_changed)
	if machine.current != null:
		text = machine.current.name


func _on_state_changed(_from: StringName, to: StringName) -> void:
	text = to
