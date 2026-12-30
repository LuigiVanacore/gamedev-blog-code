@tool
extends BTAction

@export var what := "sword"


func _generate_name() -> String:
	return "Attack with %s" % what


func _tick(_delta: float) -> Status:
	var target: String = blackboard.get_var(&"target")
	print("  %s -> %s" % [what, target])
	return SUCCESS
