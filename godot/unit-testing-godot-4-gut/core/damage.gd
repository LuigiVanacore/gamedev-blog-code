class_name Damage
extends RefCounted
## The damage formula. The same numbers in always give the same number out.


static func calculate(power: int, attacker: Monster, defender: Monster, luck := 1.0) -> int:
	var base := float(power) * attacker.attack / defender.defense
	return maxi(1, roundi(base * type_factor(attacker.type, defender.type) * luck))


## Fire beats leaf, leaf beats water, water beats fire.
static func type_factor(attacker: Monster.Type, defender: Monster.Type) -> float:
	if attacker == defender:
		return 1.0
	return 2.0 if posmod(attacker - defender, 3) == 1 else 0.5
