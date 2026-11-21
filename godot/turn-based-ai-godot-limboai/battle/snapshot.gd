class_name Snapshot
extends RefCounted
## What a fighter is allowed to know when it chooses. The tasks only read from here.

var me: Fighter
var target: Fighter
var commands: Array[Command]


func _init(p_me: Fighter, p_target: Fighter) -> void:
	me = p_me
	target = p_target
	for move in me.moves:
		commands.append(Command.attack(move))
	if me.potions > 0 and me.hp < Fighter.MAX_HP:
		commands.append(Command.potion())


func attacks() -> Array[Command]:
	return commands.filter(func(command: Command) -> bool: return command.move != null)


func damage(command: Command) -> float:
	return command.move.power * command.move.factor_against(target.type)


## Damage multiplied by the chance to hit.
func expected_damage(command: Command) -> float:
	return damage(command) * command.move.accuracy / 100.0
