extends Node2D
# A tower that shoots the nearest creature. It has four mistakes.

var creatures = []
var reach = 120
var damage = "5"


func nearest():
	var best
	var best_distance = reach
	for creature in creatures:
		var distance = position.distance_to(creature.position)
		if distance < best_distance:
			best = creature
			best_distance = distance
	return best


func shoot():
	var target = nearest()
	target.hit(damage)
	if target.heatlh <= 0:
		creatures.remove(target)
