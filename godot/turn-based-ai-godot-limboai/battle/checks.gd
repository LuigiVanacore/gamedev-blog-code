extends "res://battle/simulate.gd"
## Checks the claims of the article that are not percentages.
##   godot --headless --path . --script res://battle/checks.gd

var _failures := 0


func _run() -> void:
	load_trees()
	var names: Array[String] = ["hard", "normal"]
	var same := true
	for number in 20:
		same = same and play(make_battle(number), names) == play(make_battle(number), names)
	_expect(same, "the same seed gives the same battle, move by move")

	var battle := Battle.new(Fighter.new("A", Move.Type.LEAF), Fighter.new("B", Move.Type.FIRE))
	_expect(battle.snapshot().commands.size() == 3, "no potion on the list with full health")
	battle.fighters[0].hp = 20
	_expect(battle.snapshot().commands.size() == 4, "a potion when it can help")
	_expect(_choose("hard", battle).move == null, "hard drinks it")
	battle.fighters[1].hp = 7
	_expect(_choose("hard", battle).label() == "Tackle", "but first ends the fight, with the move that cannot miss")
	battle.fighters[0].potions = 0
	battle.fighters[1].hp = 100
	_expect(_choose("hard", battle).label() == "Spark", "without potions it attacks")

	print("The next line is an error on purpose")
	var waiting := BTSequence.new()
	var pause := BTWait.new()
	pause.duration = 0.5
	waiting.add_child(pause)
	waiting.add_child((load("res://ai/tasks/battle/strongest_move.gd") as GDScript).new())
	var tree := BehaviorTree.new()
	tree.set_root_task(waiting)
	_expect(_ai.choose(tree, battle.snapshot(), battle.rng).label() == "Tackle", "a task that waits leaves the first command")

	print("%d failed" % _failures)
	_ai.free()
	quit(1 if _failures > 0 else 0)


func _expect(condition: bool, label: String) -> void:
	print("  %s  %s" % ["PASS" if condition else "FAIL", label])
	if not condition:
		_failures += 1
