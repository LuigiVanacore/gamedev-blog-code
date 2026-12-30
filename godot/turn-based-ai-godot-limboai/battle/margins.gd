extends "res://battle/simulate.gd"
## How much the result moves when the same question is asked again with other seeds.
##   godot --headless --path . --script res://battle/margins.gd

const GROUPS := 20


func _run() -> void:
	load_trees()
	for duels: int in [20, 200, 2000]:
		var results: Array[float] = []
		for group in GROUPS:
			results.append(100.0 * wins("hard", "normal", duels, 10_000 + group * duels) / duels)
		print("%5d battles, %d times: from %.1f%% to %.1f%%" % [duels, GROUPS, results.min(), results.max()])
	_ai.free()
	quit()
