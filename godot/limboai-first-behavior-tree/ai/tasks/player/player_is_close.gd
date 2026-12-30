@tool
extends BTCondition
## Succeeds while the player is near. The agent must have a `player`.

@export var distance := 64.0


func _generate_name() -> String:
	return "Player closer than %d" % distance


func _tick(_delta: float) -> Status:
	var villager: Villager = agent
	if villager.player == null:
		return FAILURE
	var close := villager.position.distance_to(villager.player.position) < distance
	return SUCCESS if close else FAILURE
