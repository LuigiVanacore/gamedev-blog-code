class_name HpBar
extends ProgressBar
## Follows the HP of a monster, sliding instead of jumping.

signal settled

const SLIDE_TIME := 0.3


func follow(monster: Monster) -> void:
	max_value = monster.max_hp
	value = monster.hp
	monster.hp_changed.connect(_on_hp_changed)


func _on_hp_changed(_from: int, to: int) -> void:
	var tween := create_tween()
	tween.tween_property(self, "value", to, SLIDE_TIME)
	tween.tween_callback(settled.emit)
