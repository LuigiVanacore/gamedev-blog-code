class_name Fighter
extends RefCounted

const MAX_HP := 100
const POTION := 40

var type: Move.Type
var hp := MAX_HP
var potions := 1
var moves: Array[Move]


func _init(p_type: Move.Type, p_moves: Array[Move]) -> void:
	type = p_type
	moves = p_moves
