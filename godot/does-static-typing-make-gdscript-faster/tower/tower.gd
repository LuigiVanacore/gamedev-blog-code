extends Node2D
# The same tower with types, and without the four mistakes.

var creatures: Array[Creature] = []
var reach := 120.0
var damage := 5


func nearest() -> Creature:
	var best: Creature = null
	var best_distance := reach
	for creature in creatures:
		var distance := position.distance_to(creature.position)
		if distance < best_distance:
			best = creature
			best_distance = distance
	return best


func shoot() -> void:
	var target := nearest()
	if target == null: # The types do not remind you: null is a valid Creature.
		return
	target.hit(damage)
	if target.health <= 0:
		creatures.erase(target)
