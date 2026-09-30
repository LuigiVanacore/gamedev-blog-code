class_name Monster
extends RefCounted
## One monster: its level, its HP and its moves. The species is shared and read-only.

var species: MonsterSpecies
var level: int
var current_hp: int
var moves: Array[MoveSlot] = []


func _init(p_species: MonsterSpecies, p_level: int) -> void:
	species = p_species
	level = p_level
	current_hp = max_hp()
	for move in species.moves_at_level(level):
		moves.append(MoveSlot.new(move))


@warning_ignore("integer_division")
func max_hp() -> int:
	return species.base_hp * 2 * level / 100 + level + 10


## Returns the HP really lost, which cannot be more than the HP left.
func take_damage(amount: int) -> int:
	var before := current_hp
	current_hp = clampi(current_hp - amount, 0, max_hp())
	return before - current_hp
