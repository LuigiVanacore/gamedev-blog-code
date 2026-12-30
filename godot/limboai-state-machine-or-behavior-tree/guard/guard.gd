class_name Guard
extends Node
## A guard without graphics: only the numbers that the versions of its AI need.

const PATROL_TICKS := 60
const MAX_HEALTH := 100
const SEE_AT := 100.0
const LOSE_AT := 130.0

var sees_player := false
var health := MAX_HEALTH
## What the guard did, tick by tick.
var log: Array[String] = []


func act(what: String) -> void:
	log.append(what)
	if what == "heal":
		health = mini(health + 2, MAX_HEALTH)


func is_hurt() -> bool:
	return health < 30


## Sees the player at one distance and loses them at a larger one.
func look(distance: float) -> void:
	if distance < SEE_AT:
		sees_player = true
	elif distance > LOSE_AT:
		sees_player = false
