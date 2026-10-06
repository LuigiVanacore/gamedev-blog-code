@tool
extends BTAction
## Walks to the chosen cell. Keeps running until the villager arrives.


func _generate_name() -> String:
	return "Walk to the cell"


func _enter() -> void:
	(agent as Villager).walk_to(blackboard.get_var(&"target_cell"))


func _tick(_delta: float) -> Status:
	return RUNNING if (agent as Villager).is_walking else SUCCESS
