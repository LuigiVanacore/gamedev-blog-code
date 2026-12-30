class_name Arena
extends Node2D
## Owns the enemies and the HUD, so it is the only one that knows both.
## Space hits the first enemy.

signal wave_cleared

const ENEMY := preload("res://arena/enemy.tscn")

var enemies: Array[Enemy] = []

@onready var hud: HUD = $HUD


func _ready() -> void:
	play_wave(3)


func play_wave(count: int) -> void:
	hud.show_message("Hit them with Space")
	for i in count:
		spawn(Vector2(160 + i * 160, 190))
	await wave_cleared
	hud.show_message("Wave cleared")


func spawn(at: Vector2) -> void:
	var enemy: Enemy = ENEMY.instantiate()
	enemy.position = at
	enemy.died.connect(_on_enemy_died.bind(enemy))
	add_child(enemy)
	enemies.append(enemy)


func _on_enemy_died(points: int, enemy: Enemy) -> void:
	hud.add_score(points)
	enemies.erase(enemy)
	if enemies.is_empty():
		wave_cleared.emit()


func _unhandled_input(event: InputEvent) -> void:
	if event.is_action_pressed("ui_accept") and not enemies.is_empty():
		enemies[0].take_damage(10)
