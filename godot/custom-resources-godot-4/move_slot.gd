class_name MoveSlot
extends RefCounted
## A move known by one monster, with the uses it has left.

var move: Move
var uses_left: int


func _init(p_move: Move) -> void:
	move = p_move
	uses_left = move.max_uses
