@tool
extends BTAction
## Repeats one thing for some ticks. Zero means forever.

@export var what := "patrol"
@export var ticks := 0

var _left := 0


func _generate_name() -> String:
	return what.capitalize()


func _enter() -> void:
	_left = ticks


func _tick(_delta: float) -> Status:
	(agent as Guard).act(what)
	_left -= 1
	return SUCCESS if _left == 0 else RUNNING
