extends Button


func _pressed() -> void:
	GameState.coins += 5
	EventBus.notice_requested.emit("You sold a turnip.")
