class_name MonsterSpecies
extends Resource
## What all the monsters of a kind have in common. Never change it while playing:
## the values of a single monster live in [Monster].

const MAX_MOVES := 4

@export var id: StringName
@export var display_name: String
@export var picture: Texture2D
@export_range(1, 200) var base_hp := 45
@export_range(1, 200) var base_attack := 45
@export var learnset: Array[LearnedMove]


## The moves a monster of this level knows: the latest ones it could learn.
func moves_at_level(level: int) -> Array[Move]:
	var known: Array[Move] = []
	for entry in learnset:
		if entry.level <= level and entry.move not in known:
			known.append(entry.move)
	return known.slice(-MAX_MOVES)
