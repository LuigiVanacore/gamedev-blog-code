class_name Guard
extends Node
## A guard without graphics: only the numbers that the two versions of its AI need.

const PATROL_TICKS := 60

var sees_player := false
## What the guard did, tick by tick.
var log: Array[String] = []


func act(what: String) -> void:
	log.append(what)
