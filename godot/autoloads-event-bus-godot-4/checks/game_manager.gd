class_name GameManager
## The old name, kept while the scripts that use it are changed one at a time.

static var coins: int:
	get:
		return GameState.coins
	set(value):
		GameState.coins = value
