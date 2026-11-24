@tool
extends BTCondition
## True this many times out of one, with the dice of the battle.

@export_range(0.0, 1.0) var probability := 0.7


func _generate_name() -> String:
	return "Chance %d%%" % roundi(probability * 100.0)


func _tick(_delta: float) -> Status:
	var rng: RandomNumberGenerator = blackboard.get_var(&"rng")
	return SUCCESS if rng.randf() < probability else FAILURE
