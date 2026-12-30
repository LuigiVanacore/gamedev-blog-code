class_name Fighter
extends RefCounted

const MAX_HP := 100
const POTION := 40

var name: String
var type: Move.Type
var hp := MAX_HP
var potions := 1
var moves: Array[Move]


## The three moves that every fighter of a type has.
func _init(p_name: String, p_type: Move.Type) -> void:
	name = p_name
	type = p_type
	moves = [
		Move.new("Tackle", type, 14),
		Move.new("Blast", type, 26, 60),
		Move.new("Spark", ((type + 2) % 3) as Move.Type, 16, 90),
	]
