extends SceneTree
## A fight with the boss, printed.
##   godot --headless --fixed-fps 60 --path . --script res://boss/fight.gd


func _init() -> void:
	_run.call_deferred()


func _run() -> void:
	var boss: Boss = (load("res://boss/boss.tscn") as PackedScene).instantiate()
	root.add_child(boss)
	print(boss.hsm.get_active_state().name)
	boss.hsm.active_state_changed.connect(
			func(state: LimboState, _previous: LimboState) -> void: print(state.name))
	for tick in 150:
		await physics_frame
		if tick == 70:
			boss.health = 40
		elif tick == 125:
			boss.health = 0
	boss.free()
	quit()
