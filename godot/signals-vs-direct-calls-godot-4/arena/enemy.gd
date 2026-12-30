class_name Enemy
extends Node2D
## Knows its health and its own bar. It does not know who is watching.

signal died(points: int)

const MAX_HEALTH := 30

@export var points := 10

var health := MAX_HEALTH

@onready var health_bar: ProgressBar = $HealthBar


## Returns the health really lost. A dead enemy cannot die again.
func take_damage(amount: int) -> int:
	if health == 0:
		return 0
	var before := health
	health = maxi(health - amount, 0)
	health_bar.value = health
	if health == 0:
		died.emit(points)
		queue_free()
	return before - health
