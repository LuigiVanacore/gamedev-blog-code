@tool
extends BTCondition


func _generate_name() -> String:
	return "Sees the player"


func _tick(_delta: float) -> Status:
	return SUCCESS if (agent as Guard).sees_player else FAILURE
