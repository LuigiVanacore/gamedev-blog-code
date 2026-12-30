extends Node2D
## The arena of the version with calls only. Space hits the first enemy.

const ENEMY := preload("res://calls/enemy.tscn")

var enemies_left := 0:
	set(value):
		enemies_left = value
		if value == 0:
			$HUD.show_message("Wave cleared")


func _ready() -> void:
	enemies_left = 3
	for i in 3:
		var enemy := ENEMY.instantiate()
		enemy.position = Vector2(160 + i * 160, 190)
		$Enemies.add_child(enemy)


func _unhandled_input(event: InputEvent) -> void:
	if event.is_action_pressed("ui_accept") and enemies_left > 0:
		$Enemies.get_child(0).take_damage(10)
