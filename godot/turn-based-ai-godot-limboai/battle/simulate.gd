extends SceneTree
## Plays many battles between the trees and prints who wins, and what a choice costs.
##   godot --headless --path . --script res://battle/simulate.gd

const DUELS := 2000
const MAX_TURNS := 200
const TREES: Array[String] = ["easy", "normal", "hard", "proud"]

var _ai := TurnAI.new()
## Loaded once. Without a reference to keep them alive, load() would read the files again
## at every turn.
var _trees := {}


func _init() -> void:
	_run.call_deferred()


func _run() -> void:
	load_trees()
	for pair: Array in [["easy", "easy"], ["normal", "easy"], ["hard", "easy"], ["hard", "normal"],
			["proud", "easy"], ["proud", "normal"], ["proud", "hard"], ["score", "normal"], ["score", "hard"]]:
		print("%-6s beats %-6s %.1f%%" % [pair[0], pair[1], 100.0 * wins(pair[0], pair[1], DUELS) / DUELS])
	print_battle(38, "hard", "normal")
	_measure()
	_ai.free()
	quit()


func load_trees() -> void:
	for file in TREES:
		_trees[file] = load("res://ai/trees/%s.tres" % file)


func wins(first: String, second: String, duels: int, start := 0) -> int:
	var count := 0
	for number in range(start, start + duels):
		var battle := make_battle(number)
		play(battle, [first, second])
		if battle.winner() == battle.fighters[0]:
			count += 1
	return count


## The same number always gives the same battle.
func make_battle(number: int) -> Battle:
	var rng := RandomNumberGenerator.new()
	rng.seed = number
	var battle := Battle.new(
			Fighter.new("A", rng.randi_range(0, 2) as Move.Type),
			Fighter.new("B", rng.randi_range(0, 2) as Move.Type))
	battle.rng = rng
	battle.turn = number % 2  # Each side starts half of the battles.
	return battle


## Plays to the end and returns what happened, one line for each turn.
func play(battle: Battle, names: Array[String]) -> Array[String]:
	var lines: Array[String] = []
	while battle.winner() == null and lines.size() < MAX_TURNS:
		lines.append(battle.play(_choose(names[battle.turn], battle)))
	return lines


func _choose(who: String, battle: Battle) -> Command:
	if who == "score":
		return ScoreAI.choose(battle.snapshot())
	return _ai.choose(_trees[who], battle.snapshot(), battle.rng)


func print_battle(number: int, first: String, second: String) -> void:
	var battle := make_battle(number)
	battle.fighters[0].name = first.capitalize()
	battle.fighters[1].name = second.capitalize()
	print("Battle %d: %s is %s, %s is %s" % [number,
			battle.fighters[0].name, Move.Type.keys()[battle.fighters[0].type],
			battle.fighters[1].name, Move.Type.keys()[battle.fighters[1].type]])
	for line in play(battle, [first, second]):
		print("  " + line)


func _measure() -> void:
	for file in TREES:
		var snapshot := make_battle(1).snapshot()
		var rng := RandomNumberGenerator.new()
		var best := INF
		for round_number in 5:
			var start := Time.get_ticks_usec()
			for i in 2000:
				_ai.choose(_trees[file], snapshot, rng)
			best = minf(best, (Time.get_ticks_usec() - start) / 2000.0)
		print("one choice, %-6s %.0f microseconds" % [file, best])
