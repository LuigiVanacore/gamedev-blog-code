extends Node
## Listed before Second in the project settings.

var second_exists := false
var second_was_ready := false


func _ready() -> void:
	second_exists = Second != null
	second_was_ready = Second.is_loaded
