class_name ScoreAI
## The same enemy without a tree: a number for each command, and the highest wins.


static func choose(snapshot: Snapshot) -> Command:
	var best := snapshot.commands[0]
	for command in snapshot.commands:
		if _score(command, snapshot) > _score(best, snapshot):
			best = command
	return best


static func _score(command: Command, snapshot: Snapshot) -> float:
	if command.move == null:
		return 100.0 if snapshot.me.hp < Fighter.MAX_HP * 0.35 else 0.0
	if snapshot.damage(command) >= snapshot.target.hp:
		return 200.0 + command.move.accuracy
	return snapshot.expected_damage(command)
