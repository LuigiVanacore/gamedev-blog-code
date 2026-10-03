class_name NeedsLevel
extends Resource
## _init() with an argument that has no default.

@export var level := 1


func _init(p_level: int) -> void:
	level = p_level
