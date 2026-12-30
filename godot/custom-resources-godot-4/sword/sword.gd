class_name Sword
extends RefCounted
## One sword that somebody owns.

const DAMAGE_PER_UPGRADE := 2

var data: SwordData
var upgrades := 0


func _init(p_data: SwordData) -> void:
	data = p_data


func damage() -> int:
	return data.damage + upgrades * DAMAGE_PER_UPGRADE


func display_name() -> String:
	return "%s +%d" % [data.display_name, upgrades] if upgrades > 0 else data.display_name
