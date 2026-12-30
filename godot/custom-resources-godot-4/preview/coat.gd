@tool
class_name Coat
extends Resource
## The colors of a monster. @tool and emit_changed() let a scene follow it while you edit.

@export var tint := Color.WHITE:
	set(value):
		tint = value
		emit_changed()
