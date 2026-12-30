@tool
extends "res://ai/tasks/wander/pick_free_cell.gd"
## Picks a cell as usual, and counts how many times it was asked.

static var tries := 0


func _tick(delta: float) -> Status:
	tries += 1
	return super(delta)
