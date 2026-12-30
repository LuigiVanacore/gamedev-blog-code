@tool
extends BTCondition


func _generate_name() -> String:
	return "Is hurt"


func _tick(_delta: float) -> Status:
	return SUCCESS if (agent as Guard).is_hurt() else FAILURE
