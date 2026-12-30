class_name Creature
extends Node2D

var health := 10


func hit(amount: int) -> void:
	health -= amount
