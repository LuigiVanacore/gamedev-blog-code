class_name MonsterView
extends VBoxContainer
## Shows one Monster. The numbers come from the monster, the name and the picture
## from its species.

@export var species: MonsterSpecies
@export_range(1, 50) var level := 5

var monster: Monster

@onready var title: Label = $Title
@onready var picture: TextureRect = $Picture
@onready var health: ProgressBar = $Health
@onready var hit: Button = $Hit


func _ready() -> void:
	hit.pressed.connect(take_damage.bind(3))
	show_monster(Monster.new(species, level))


## Also for a monster that already exists, for example one that waits in the party.
func show_monster(p_monster: Monster) -> void:
	monster = p_monster
	picture.texture = monster.species.picture
	health.max_value = monster.max_hp()
	_refresh()


func take_damage(amount: int) -> void:
	monster.take_damage(amount)
	_refresh()


func _refresh() -> void:
	title.text = "%s  Lv %d" % [monster.species.display_name, monster.level]
	health.value = monster.current_hp
	hit.disabled = monster.current_hp == 0
