class_name Make
extends RefCounted
## Ready-made objects for the tests. The numbers are round on purpose:
## 20 power between two of these is exactly 20 damage.


static func monster(type := Monster.Type.FIRE, max_hp := 100) -> Monster:
	return Monster.new(type, 50, 50, max_hp)


static func dice(number := 1) -> RandomNumberGenerator:
	var rng := RandomNumberGenerator.new()
	rng.seed = number
	return rng


static func battle(number := 1) -> Battle:
	return Battle.new(monster(), monster(), dice(number))
