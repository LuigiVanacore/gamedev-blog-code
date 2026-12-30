extends Node2D
## A circle moved with the arrow keys.

const SPEED := 160.0


func _process(delta: float) -> void:
	position += Input.get_vector("ui_left", "ui_right", "ui_up", "ui_down") * SPEED * delta


func _draw() -> void:
	draw_circle(Vector2.ZERO, 10.0, Color.GOLD)
