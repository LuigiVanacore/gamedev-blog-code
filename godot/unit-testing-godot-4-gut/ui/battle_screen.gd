class_name BattleScreen
extends Control
## Shows a battle and passes the button on. It decides nothing.

var battle: Battle

@onready var player_bar: HpBar = $PlayerBar
@onready var enemy_bar: HpBar = $EnemyBar
@onready var attack_button: Button = $AttackButton


func _ready() -> void:
	attack_button.pressed.connect(_on_attack_pressed)


func start(p_battle: Battle) -> void:
	battle = p_battle
	player_bar.follow(battle.player)
	enemy_bar.follow(battle.enemy)


func _on_attack_pressed() -> void:
	battle.play_turn()
	attack_button.disabled = battle.is_finished()
