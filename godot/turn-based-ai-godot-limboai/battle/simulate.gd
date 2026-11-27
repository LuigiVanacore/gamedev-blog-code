extends SceneTree
## Plays many battles between the trees and prints who wins, and what a choice costs.
##   godot --headless --path . --script res://battle/simulate.gd

const DUELS := 2000
const MAX_TURNS := 200

var _ai := TurnAI.new()
## Loaded once. Without a reference to keep them alive, load() would read the files again
## at every turn.
var _trees := {}


func _init() -> void:
	_run.call_deferred()


func _run() -> void:
	for file: String in ["easy", "normal", "hard"]:
		_trees[file] = load("res://ai/trees/%s.tres" % file)
	for pair: Array in [["easy", "easy"], ["normal", "easy"], ["hard", "easy"], ["hard", "normal"]]:
		var wins := 0
		for number in DUELS:
			if play(number, _trees[pair[0]], _trees[pair[1]]) == 0:
				wins += 1
		print("%-6s beats %-6s %.1f%%" % [pair[0], pair[1], 100.0 * wins / DUELS])
	for file: String in ["easy", "normal", "hard"]:
		var snapshot := Snapshot.new(_fighter(0), _fighter(1))
		var rng := RandomNumberGenerator.new()
		var start := Time.get_ticks_usec()
		for i in 5000:
			_ai.choose(_trees[file], snapshot, rng)
		print("one choice, %-6s %.0f microseconds" % [file, (Time.get_ticks_usec() - start) / 5000.0])
	_ai.free()
	quit()


## Returns the index of the winner. The same number always gives the same battle.
func play(number: int, first: BehaviorTree, second: BehaviorTree) -> int:
	var rng := RandomNumberGenerator.new()
	rng.seed = number
	var fighters: Array[Fighter] = [_fighter(rng.randi_range(0, 2)), _fighter(rng.randi_range(0, 2))]
	var trees: Array[BehaviorTree] = [first, second]
	var turn := number % 2  # Each side starts half of the battles.
	for i in MAX_TURNS:
		var me := fighters[turn]
		var target := fighters[1 - turn]
		var command := _ai.choose(trees[turn], Snapshot.new(me, target), rng)
		if command.move == null:
			me.potions -= 1
			me.hp = mini(Fighter.MAX_HP, me.hp + Fighter.POTION)
		elif rng.randi_range(1, 100) <= command.move.accuracy:
			target.hp -= roundi(command.move.power * command.move.factor_against(target.type))
		if target.hp <= 0:
			return turn
		turn = 1 - turn
	return -1


func _fighter(index: int) -> Fighter:
	var type := index as Move.Type
	return Fighter.new(type, [
		Move.new("Tackle", type, 14),
		Move.new("Blast", type, 26, 60),
		Move.new("Spark", ((index + 2) % 3) as Move.Type, 16, 90),
	])
