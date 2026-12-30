extends CanvasLayer
## Day, time and coins at the top, notices at the bottom.

@onready var status: Label = $Status


func _ready() -> void:
	GameClock.minute_passed.connect(_refresh.unbind(1))
	GameClock.day_started.connect(_refresh.unbind(1))
	GameState.coins_changed.connect(_refresh.unbind(1))
	_refresh()


@warning_ignore("integer_division")
func _refresh() -> void:
	status.text = "Day %d   %02d:%02d   %d coins" % [
			GameClock.day, GameClock.minute / 60, GameClock.minute % 60, GameState.coins]
