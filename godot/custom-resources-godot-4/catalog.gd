class_name Catalog
extends Resource
## Every definition used by the game.

@export var species: Array[MonsterSpecies]
@export var moves: Array[Move]


func find_species(id: StringName) -> MonsterSpecies:
	for entry in species:
		if entry.id == id:
			return entry
	push_error("Unknown species: %s" % id)
	return null
