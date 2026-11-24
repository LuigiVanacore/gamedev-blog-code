@tool
extends BattleAction


func _generate_name() -> String:
	return "Strongest move"


func _tick(_delta: float) -> Status:
	var best: Command = null
	for command in snapshot.attacks():
		if best == null or snapshot.expected_damage(command) > snapshot.expected_damage(best):
			best = command
	return choose(best)
