class_name BadMonster
extends Node2D

@export var stats: BadStats


func take_damage(amount: int) -> void:
	stats.current_hp -= amount
