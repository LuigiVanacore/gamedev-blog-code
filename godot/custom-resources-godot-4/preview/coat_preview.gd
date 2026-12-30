@tool
extends Sprite2D
## Wears a coat, also inside the editor.

@export var coat: Coat:
	set(value):
		if coat:
			coat.changed.disconnect(_refresh)
		coat = value
		if coat:
			coat.changed.connect(_refresh)
		_refresh()


func _refresh() -> void:
	modulate = coat.tint if coat else Color.WHITE
