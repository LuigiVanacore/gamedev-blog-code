@tool
extends BattleAction
## The most accurate move among those that end the fight now. Fails if there is none.


func _generate_name() -> String:
	return "Finishing move"


func _tick(_delta: float) -> Status:
	var best: Command = null
	for command in snapshot.attacks():
		if snapshot.damage(command) < snapshot.target.hp:
			continue
		if best == null or command.move.accuracy > best.move.accuracy:
			best = command
	return choose(best)
