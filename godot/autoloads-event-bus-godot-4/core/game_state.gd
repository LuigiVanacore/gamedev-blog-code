extends Node
## What the player owns. It outlives every map, so somebody must reset it.

signal coins_changed(coins: int)

const START_COINS := 10

var coins := START_COINS:
	set(value):
		coins = value
		coins_changed.emit(coins)


func _ready() -> void:
	EventBus.sleep_requested.connect(_on_sleep_requested)


## The only way to start again. Everything global is reset from here.
func new_game() -> void:
	coins = START_COINS
	GameClock.new_game()


func _on_sleep_requested() -> void:
	await SceneRouter.cover(GameClock.end_day)
	EventBus.notice_requested.emit("Day %d. Good morning." % GameClock.day)
