extends Control
## Starts a battle with real dice, to play it by hand.


func _ready() -> void:
	var rng := RandomNumberGenerator.new()
	var fire := Monster.new(Monster.Type.FIRE)
	var water := Monster.new(Monster.Type.WATER, 25)
	($BattleScreen as BattleScreen).start(Battle.new(fire, water, rng))
