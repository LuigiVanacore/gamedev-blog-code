extends Node
## Plays the arena without a window, and checks what the article says about
## bind, await and deferred connections.
##   godot --headless --path . res://arena/arena_test.tscn

signal ready_to_start

var failures := 0
var resumed := false
var wrong_order_ran := false


func _ready() -> void:
	await _check_arena()
	await _check_calls()
	_check_bind_order()
	_check_dies_once()
	_check_alone()
	await _check_loop(0, 2)
	await _check_loop(CONNECT_DEFERRED, 3)
	await _check_late_await()
	print("%d failed" % failures)
	get_tree().quit(1 if failures > 0 else 0)


func _check_arena() -> void:
	print("A whole wave")
	var arena: Arena = (load("res://arena/arena.tscn") as PackedScene).instantiate()
	add_child(arena)
	var bar := arena.enemies[0].health_bar
	arena.enemies[0].take_damage(10)
	_expect(bar.value == 20.0, "the enemy calls its own bar")
	while not arena.enemies.is_empty():
		arena.enemies[0].take_damage(10)
	_expect(arena.hud.score == 30, "three enemies give 30 points")
	await get_tree().process_frame
	_expect(arena.hud.message_label.text == "Wave cleared", "the code after await runs")
	arena.free()


## The version with calls looks for /root/Arena, so it must be there.
func _check_calls() -> void:
	print("The version with calls, in its own arena")
	var arena: Node = (load("res://calls/arena.tscn") as PackedScene).instantiate()
	get_tree().root.add_child.call_deferred(arena)
	await get_tree().process_frame
	await get_tree().process_frame
	for enemy in arena.get_node(^"Enemies").get_children():
		enemy.take_damage(30)
	_expect(arena.get_node(^"HUD").score == 30, "three enemies give 30 points")
	_expect(arena.enemies_left == 0, "and the wave is over")
	arena.free()


func _check_bind_order() -> void:
	print("A handler with the arguments in the wrong order")
	var enemy := _enemy()
	enemy.died.connect(_on_wrong_order.bind(enemy))
	enemy.take_damage(30)
	_expect(not wrong_order_ran, "it never runs (error above expected)")


func _on_wrong_order(_enemy_first: Enemy, _points: int) -> void:
	wrong_order_ran = true


func _check_dies_once() -> void:
	print("Three hits on an enemy with no health left")
	var enemy := _enemy()
	var deaths := [0]
	enemy.died.connect(func(_points: int) -> void: deaths[0] += 1)
	for i in 3:
		enemy.take_damage(30)
	_expect(deaths[0] == 1, "died is emitted once")


func _check_alone() -> void:
	print("An enemy that nobody listens to")
	_expect(_enemy().take_damage(100) == 30, "works alone, and returns the health lost")


## An explosion hits every enemy, and the listener takes the dead out of the list.
func _check_loop(flags: int, expected: int) -> void:
	print("Removing from the list in the listener, flags %d" % flags)
	var enemies: Array[Enemy] = [_enemy(), _enemy(), _enemy()]
	var hits := 0
	for enemy in enemies:
		enemy.died.connect(_remove.bind(enemy, enemies), flags)
	for enemy in enemies:
		enemy.take_damage(30)
		hits += 1
	_expect(hits == expected, "the explosion hits %d of 3" % hits)
	await get_tree().process_frame


func _remove(_points: int, dead: Enemy, enemies: Array[Enemy]) -> void:
	enemies.erase(dead)


func _check_late_await() -> void:
	print("await after the signal")
	ready_to_start.emit()
	_wait_for_start()
	await get_tree().process_frame
	_expect(not resumed, "it still waits: the signal was already gone")


func _wait_for_start() -> void:
	await ready_to_start
	resumed = true


func _enemy() -> Enemy:
	var enemy: Enemy = (load("res://arena/enemy.tscn") as PackedScene).instantiate()
	add_child(enemy)
	return enemy


func _expect(condition: bool, label: String) -> void:
	print("  %s  %s" % ["PASS" if condition else "FAIL", label])
	if not condition:
		failures += 1
