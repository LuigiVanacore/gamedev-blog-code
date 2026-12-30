class_name Walker
extends Node2D
## The same idea without a grid: Godot finds the way on a navigation mesh.

const SPEED := 120.0

@export var destination := Vector2(300, 300)

@onready var navigation: NavigationAgent2D = $NavigationAgent2D


func step(delta: float) -> void:
	position = position.move_toward(navigation.get_next_path_position(), SPEED * delta)


func _draw() -> void:
	draw_circle(Vector2.ZERO, 12.0, Color.CORNFLOWER_BLUE)
