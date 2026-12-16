extends GutTest

const FIRE := Monster.Type.FIRE
const WATER := Monster.Type.WATER
const LEAF := Monster.Type.LEAF


func test_same_type_does_the_plain_damage() -> void:
	assert_eq(Damage.calculate(20, Make.monster(), Make.monster()), 20)


func test_types(params: Array = use_parameters([
	[FIRE, LEAF, 40], [LEAF, WATER, 40], [WATER, FIRE, 40],
	[LEAF, FIRE, 10], [WATER, LEAF, 10], [FIRE, WATER, 10],
])) -> void:
	var attacker := Make.monster(params[0])
	var defender := Make.monster(params[1])
	assert_eq(Damage.calculate(20, attacker, defender), params[2])


func test_bad_luck_lowers_the_damage() -> void:
	assert_eq(Damage.calculate(20, Make.monster(), Make.monster(), 0.85), 17)


func test_a_hit_always_does_something() -> void:
	var tank := Monster.new(WATER, 50, 9999)
	assert_eq(Damage.calculate(1, Make.monster(FIRE), tank), 1)
