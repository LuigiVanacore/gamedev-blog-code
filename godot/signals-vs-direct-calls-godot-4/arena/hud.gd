class_name HUD
extends CanvasLayer
## Shows what it is told. It never asks the game for anything.

var score := 0

@onready var score_label: Label = $ScoreLabel
@onready var message_label: Label = $MessageLabel


func add_score(points: int) -> void:
	score += points
	score_label.text = "Score %d" % score


func show_message(text: String) -> void:
	message_label.text = text
