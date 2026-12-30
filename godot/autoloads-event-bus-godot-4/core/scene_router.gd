extends CanvasLayer
## Covers the screen, does something behind it, and shows the screen again.

const FADE_TIME := 0.25

var _busy := false

@onready var shade: ColorRect = $Shade


func go_to(map_path: String) -> void:
	await cover(func() -> void:
		if get_tree().change_scene_to_file(map_path) == OK:
			await get_tree().scene_changed)


## Ignored while another fade is running, so a door touched twice opens once.
func cover(action: Callable) -> void:
	if _busy:
		return
	_busy = true
	GameClock.hold(&"fade")
	shade.show()
	await _fade_to(1.0)
	await action.call()
	await _fade_to(0.0)
	shade.hide()
	GameClock.release(&"fade")
	_busy = false


func _fade_to(alpha: float) -> void:
	var tween := create_tween()
	tween.tween_property(shade, "modulate:a", alpha, FADE_TIME)
	await tween.finished
