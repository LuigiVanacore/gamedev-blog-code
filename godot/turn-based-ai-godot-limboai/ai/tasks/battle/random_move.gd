@tool
extends BattleAction


func _generate_name() -> String:
	return "Random move"


func _tick(_delta: float) -> Status:
	var attacks := snapshot.attacks()
	return choose(attacks[rng.randi_range(0, attacks.size() - 1)])
