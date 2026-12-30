extends Node
## Uses the enemy with calls in a scene that is not the arena. Prints an error on purpose.
##   godot --headless --path . res://calls/alone.tscn


func _ready() -> void:
	var enemy: Node = (load("res://calls/enemy.tscn") as PackedScene).instantiate()
	add_child(enemy)
	enemy.take_damage(30)
	get_tree().quit()
