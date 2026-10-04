class_name Villager
extends Node2D
## Walks on a grid, one cell at a time. The behavior tree decides where.

const CELL_SIZE := 32
const STEP_TIME := 0.3

@export var wander_radius := 3

var cell := Vector2i(10, 6)
var home := cell
var is_walking := false


func _ready() -> void:
	position = cell * CELL_SIZE


func can_walk_to(target: Vector2i) -> bool:
	var distance := (target - home).abs()
	return maxi(distance.x, distance.y) <= wander_radius


func walk_to(target: Vector2i) -> void:
	cell = target
	is_walking = true
	var tween := create_tween()
	tween.tween_property(self, "position", Vector2(target * CELL_SIZE), STEP_TIME)
	await tween.finished
	is_walking = false


func _draw() -> void:
	draw_circle(Vector2.ZERO, 12.0, Color.CORNFLOWER_BLUE)
