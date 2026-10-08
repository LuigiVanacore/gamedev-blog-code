extends SceneTree
## Prints which task of the villager is running, for 12 seconds of game time.
##   godot --headless --fixed-fps 60 --path . --script res://wander/trace.gd

const SECONDS := 12


func _init() -> void:
	_run.call_deferred()


func _run() -> void:
	seed(3)
	var villager: Villager = (load("res://wander/villager.tscn") as PackedScene).instantiate()
	root.add_child(villager)
	var player: BTPlayer = villager.get_node("BTPlayer")
	var last := ""
	for tick in SECONDS * 60:
		await physics_frame
		var sequence := player.get_bt_instance().get_root_task()
		for i in sequence.get_child_count():
			var task := sequence.get_child(i)
			if task.status == BTTask.RUNNING and task.get_task_name() != last:
				last = task.get_task_name()
				print("%5.2f s  %-22s cell %s" % [tick / 60.0, last, villager.cell])
	villager.free()
	quit()
