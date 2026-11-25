@tool
extends BattleAction


func _generate_name() -> String:
	return "Use a potion"


func _tick(_delta: float) -> Status:
	for command in snapshot.commands:
		if command.move == null:
			return choose(command)
	return FAILURE
