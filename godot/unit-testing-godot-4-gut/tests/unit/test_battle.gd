extends GutTest

const BATTLES := 500
const MAX_TURNS := 50


## Plays a whole battle and returns the HP of both after every turn.
func _play(battle: Battle) -> Array[Vector2i]:
	var history: Array[Vector2i] = []
	while not battle.is_finished() and history.size() < MAX_TURNS:
		battle.play_turn()
		history.append(Vector2i(battle.player.hp, battle.enemy.hp))
	return history


func test_the_same_seed_gives_the_same_battle() -> void:
	assert_eq(_play(Make.battle(7)), _play(Make.battle(7)))
	assert_ne(_play(Make.battle(7)), _play(Make.battle(8)))


func test_one_hit_in_ten_is_critical() -> void:
	var battle := Make.battle()
	var criticals := 0
	for i in 10_000:
		if battle.roll_luck() > 1.0:
			criticals += 1
	assert_between(criticals, 900, 1100)


func test_a_fainted_enemy_does_not_answer() -> void:
	var battle := Battle.new(Make.monster(), Make.monster(Monster.Type.FIRE, 1), Make.dice())
	battle.play_turn()
	assert_true(battle.enemy.has_fainted())
	assert_eq(battle.player.hp, 100)


func test_every_battle_has_one_winner() -> void:
	for number in BATTLES:
		var battle := Make.battle(number)
		var history := _play(battle)
		if battle.player.has_fainted() == battle.enemy.has_fainted():
			fail_test("Battle %d, after %d turns: %s" % [number, history.size(), history[-1]])
			return
	pass_test("%d battles, one winner each" % BATTLES)
