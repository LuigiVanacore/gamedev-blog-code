@tool
extends BTAction
## Turns towards the player. It takes no time, so it succeeds at once.


func _generate_name() -> String:
	return "Look at the player"


func _tick(_delta: float) -> Status:
	var villager: Villager = agent
	villager.face(villager.player.position)
	return SUCCESS
