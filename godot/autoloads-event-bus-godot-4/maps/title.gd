extends Control

@onready var new_game: Button = $NewGame


func _ready() -> void:
	GameClock.hold(&"no_game")
	new_game.pressed.connect(_on_new_game_pressed)


func _on_new_game_pressed() -> void:
	GameState.new_game()
	SceneRouter.go_to("res://maps/field.tscn")
