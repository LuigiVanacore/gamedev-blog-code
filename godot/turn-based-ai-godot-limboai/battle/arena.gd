extends Control
## The player against a tree. This script only shows the battle: the rules are in Battle.

## The difficulty: choose easy.tres, normal.tres, hard.tres or proud.tres.
@export var enemy_tree: BehaviorTree

var battle := Battle.new(Fighter.new("Otter", Move.Type.WATER), Fighter.new("Slime", Move.Type.FIRE))

@onready var ai: TurnAI = $TurnAI
@onready var story: Label = $Story
@onready var buttons: HBoxContainer = $Buttons
@onready var health: Array[ProgressBar] = [$PlayerHealth, $EnemyHealth]


func _ready() -> void:
	_refresh("A slime blocks the way.")
	_ask_player()


func _ask_player() -> void:
	for command in battle.snapshot().commands:
		var button := Button.new()
		button.text = command.label()
		button.pressed.connect(_on_command_chosen.bind(command))
		buttons.add_child(button)


func _on_command_chosen(command: Command) -> void:
	for button in buttons.get_children():
		button.queue_free()
	_refresh(battle.play(command))
	if battle.winner() == null:
		# The pause is here, in the code that shows the battle. The tree never waits.
		await get_tree().create_timer(0.8).timeout
		_refresh(battle.play(ai.choose(enemy_tree, battle.snapshot(), battle.rng)))
	if battle.winner():
		story.text += "\n%s wins." % battle.winner().name
	else:
		_ask_player()


func _refresh(line: String) -> void:
	story.text = line
	for i in 2:
		health[i].value = battle.fighters[i].hp
