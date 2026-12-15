class_name Monster
extends RefCounted
## One monster in a battle. It knows its HP and tells who listens when they change.

signal hp_changed(from: int, to: int)
signal fainted

enum Type { FIRE, WATER, LEAF }

var type: Type
var attack: int
var defense: int
var max_hp: int
var hp: int


func _init(p_type: Type, p_attack := 50, p_defense := 50, p_max_hp := 100) -> void:
	type = p_type
	attack = p_attack
	defense = p_defense
	max_hp = p_max_hp
	hp = max_hp


func take_damage(amount: int) -> void:
	if amount < 0:
		push_error("Negative damage: %d" % amount)
		return
	if has_fainted():
		return
	var before := hp
	hp = maxi(0, hp - amount)
	hp_changed.emit(before, hp)
	if hp == 0:
		fainted.emit()


func has_fainted() -> bool:
	return hp == 0
