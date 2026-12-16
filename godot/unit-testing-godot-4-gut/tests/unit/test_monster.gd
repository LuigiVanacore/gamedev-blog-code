extends GutTest

var monster: Monster


func before_each() -> void:
	monster = Make.monster()
	watch_signals(monster)


func test_damage_is_told_to_who_listens() -> void:
	monster.take_damage(30)
	assert_eq(monster.hp, 70)
	assert_signal_emitted_with_parameters(monster, "hp_changed", [100, 70])
	assert_signal_not_emitted(monster, "fainted")


func test_hp_stop_at_zero() -> void:
	monster.take_damage(999)
	assert_eq(monster.hp, 0)
	assert_true(monster.has_fainted())


func test_it_faints_only_once() -> void:
	monster.take_damage(999)
	monster.take_damage(999)
	assert_signal_emit_count(monster, "fainted", 1)


func test_negative_damage_is_refused() -> void:
	monster.take_damage(-5)
	assert_eq(monster.hp, 100)
	assert_push_error("Negative damage")
