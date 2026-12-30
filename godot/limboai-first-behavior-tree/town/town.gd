class_name Town
extends Node2D
## Knows which cells are walls and who stands where. Nobody else does.

const CELL_SIZE := 32

@export var size := Vector2i(20, 11)
@export var walls: Array[Vector2i] = []

var _taken: Dictionary[Vector2i, Node] = {}


func is_free(cell: Vector2i) -> bool:
	return (Rect2i(Vector2i.ZERO, size).has_point(cell)
			and cell not in walls and not _taken.has(cell))


## Moves somebody to a cell. The old cell is free again from this moment.
func occupy(cell: Vector2i, who: Node) -> void:
	leave(who)
	_taken[cell] = who


func leave(who: Node) -> void:
	var old: Variant = _taken.find_key(who)
	if old != null:
		_taken.erase(old)


func center_of(cell: Vector2i) -> Vector2:
	return (Vector2(cell) + Vector2(0.5, 0.5)) * CELL_SIZE


func _draw() -> void:
	draw_rect(Rect2(Vector2.ZERO, size * CELL_SIZE), Color("23272e"))
	for wall in walls:
		draw_rect(Rect2(wall * CELL_SIZE, Vector2.ONE * CELL_SIZE), Color("4a5260"))
