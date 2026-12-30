class_name Villager
extends Node2D
## Walks on the grid of the town, one cell at a time. The behavior tree decides where.

const STEP_TIME := 0.3

@export var home := Vector2i(10, 6)
@export var wander_radius := 3
@export var town: Town
@export var player: Node2D

var cell: Vector2i
var is_walking := false
var facing := Vector2.DOWN


func _ready() -> void:
	cell = home
	position = town.center_of(cell)
	town.occupy(cell, self)


func _exit_tree() -> void:
	town.leave(self)


func can_walk_to(target: Vector2i) -> bool:
	var distance := (target - home).abs()
	return maxi(distance.x, distance.y) <= wander_radius and town.is_free(target)


func walk_to(target: Vector2i) -> void:
	face(town.center_of(target))
	cell = target
	town.occupy(cell, self)
	is_walking = true
	var tween := create_tween()
	tween.tween_property(self, "position", town.center_of(cell), STEP_TIME)
	await tween.finished
	is_walking = false


func face(point: Vector2) -> void:
	facing = position.direction_to(point)
	queue_redraw()


func _draw() -> void:
	draw_circle(Vector2.ZERO, 12.0, Color.CORNFLOWER_BLUE)
	draw_circle(facing * 8.0, 3.0, Color.WHITE)
