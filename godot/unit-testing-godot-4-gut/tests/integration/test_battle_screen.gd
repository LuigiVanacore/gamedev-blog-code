extends GutTest

const SCREEN := preload("res://ui/battle_screen.tscn")

var screen: BattleScreen


func before_each() -> void:
	screen = add_child_autofree(SCREEN.instantiate())
	screen.start(Make.battle())


func test_the_bar_slides_to_the_new_hp() -> void:
	screen.battle.enemy.take_damage(40)
	assert_eq(screen.enemy_bar.value, 100.0, "it has not moved yet")
	await wait_for_signal(screen.enemy_bar.settled, 1.0)
	assert_eq(screen.enemy_bar.value, 60.0)


func test_the_button_plays_until_somebody_wins() -> void:
	for turn in 50:
		if screen.attack_button.disabled:
			break
		screen.attack_button.pressed.emit()
	assert_true(screen.battle.is_finished())
	assert_true(screen.attack_button.disabled, "nothing to press after the end")
