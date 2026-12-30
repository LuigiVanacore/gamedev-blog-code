class_name Battle
extends RefCounted
## The rules. No trees, no buttons and no screen, so it can also run 2,000 times.

var fighters: Array[Fighter]
## Index of the fighter that must choose.
var turn := 0
var rng := RandomNumberGenerator.new()


func _init(first: Fighter, second: Fighter) -> void:
	fighters = [first, second]


## What the fighter of this turn is allowed to know.
func snapshot() -> Snapshot:
	return Snapshot.new(fighters[turn], fighters[1 - turn])


## Applies the command, passes the turn and returns one line for the screen.
func play(command: Command) -> String:
	var me := fighters[turn]
	var target := fighters[1 - turn]
	turn = 1 - turn
	if command.move == null:
		me.potions -= 1
		me.hp = mini(Fighter.MAX_HP, me.hp + Fighter.POTION)
		return "%s drinks a potion: %d HP" % [me.name, me.hp]
	if rng.randi_range(1, 100) > command.move.accuracy:
		return "%s uses %s and misses" % [me.name, command.move.name]
	var damage := roundi(command.move.power * command.move.factor_against(target.type))
	target.hp = maxi(target.hp - damage, 0)
	return "%s uses %s: -%d, %s has %d HP" % [
			me.name, command.move.name, damage, target.name, target.hp]


## The fighter still standing, or null while both are.
func winner() -> Fighter:
	for i in 2:
		if fighters[1 - i].hp == 0:
			return fighters[i]
	return null
