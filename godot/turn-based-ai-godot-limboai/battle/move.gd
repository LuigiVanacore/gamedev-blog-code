class_name Move
extends RefCounted

enum Type { FIRE, WATER, LEAF }

var name: String
var type: Type
var power: int
var accuracy: int


func _init(p_name: String, p_type: Type, p_power: int, p_accuracy := 100) -> void:
	name = p_name
	type = p_type
	power = p_power
	accuracy = p_accuracy


## Fire beats leaf, leaf beats water, water beats fire.
func factor_against(target: Type) -> float:
	if posmod(type - target, 3) == 1:
		return 2.0
	return 1.0 if type == target else 0.5
