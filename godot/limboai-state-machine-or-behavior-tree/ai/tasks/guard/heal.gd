@tool
extends BTAction
## Heals a little at every tick, until the health is full.


func _generate_name() -> String:
	return "Heal until full"


func _tick(_delta: float) -> Status:
	var guard: Guard = agent
	guard.act("heal")
	return SUCCESS if guard.health == Guard.MAX_HEALTH else RUNNING
