extends Button


func _pressed() -> void:
	EventBus.sleep_requested.emit()
