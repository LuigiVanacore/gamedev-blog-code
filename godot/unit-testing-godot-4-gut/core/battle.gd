class_name Battle
extends RefCounted
## The rules of a fight. There is no node in here, and the dice come from outside.

const POWER := 20
const MIN_LUCK := 0.85
const CRITICAL_CHANCE := 0.1
const CRITICAL_FACTOR := 1.5

var player: Monster
var enemy: Monster

var _rng: RandomNumberGenerator


func _init(p_player: Monster, p_enemy: Monster, rng: RandomNumberGenerator) -> void:
	player = p_player
	enemy = p_enemy
	_rng = rng


## The player attacks, and the enemy answers if it is still standing.
func play_turn() -> void:
	_attack(player, enemy)
	if not enemy.has_fainted():
		_attack(enemy, player)


func is_finished() -> bool:
	return player.has_fainted() or enemy.has_fainted()


## A number that multiplies the damage. One time in ten it is a critical hit.
func roll_luck() -> float:
	var luck := _rng.randf_range(MIN_LUCK, 1.0)
	return luck * CRITICAL_FACTOR if _rng.randf() < CRITICAL_CHANCE else luck


func _attack(attacker: Monster, defender: Monster) -> void:
	defender.take_damage(Damage.calculate(POWER, attacker, defender, roll_luck()))
