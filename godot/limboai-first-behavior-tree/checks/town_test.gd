extends Node
## Checks the town, the reaction to the player and the walk on a navigation mesh.
##   godot --headless --fixed-fps 60 --path . res://checks/town_test.tscn

const COUNT_TRIES := preload("res://checks/count_tries.gd")

var failures := 0


func _ready() -> void:
	seed(7)
	await _check_town()
	await _check_player()
	await _check_closed_in()
	await _check_navigation()
	print("%d failed" % failures)
	get_tree().quit(1 if failures > 0 else 0)


func _check_town() -> void:
	print("Three villagers for two minutes")
	var town: Town = (load("res://town/town.tscn") as PackedScene).instantiate()
	add_child(town)
	var shared := 0
	var in_walls := 0
	var moves := 0
	var villagers := town.find_children("*", "Node2D", false).filter(
			func(node: Node) -> bool: return node is Villager)
	var last := villagers.map(func(v: Villager) -> Vector2i: return v.cell)
	for tick in 7200:
		await get_tree().physics_frame
		var cells := villagers.map(func(v: Villager) -> Vector2i: return v.cell)
		for i in cells.size():
			moves += int(cells[i] != last[i])
			shared += int(cells.count(cells[i]) > 1)
			in_walls += int(cells[i] in town.walls)
		last = cells
	_expect(moves > 60, "they walk (%d steps)" % moves)
	_expect(shared == 0, "two of them are never in the same cell")
	_expect(in_walls == 0, "and never in a wall")
	town.free()


func _check_player() -> void:
	print("The player comes close, then leaves")
	var town: Town = (load("res://town/town.tscn") as PackedScene).instantiate()
	add_child(town)
	var ada: Villager = town.get_node(^"Ada")
	var player: Node2D = town.get_node(^"Player")
	for tick in 90:
		await get_tree().physics_frame
	player.position = ada.position + Vector2(40, 0)
	await get_tree().physics_frame
	await get_tree().physics_frame
	_expect(ada.facing.x > 0.7, "Ada turns within two updates")
	for tick in 30:
		await get_tree().physics_frame
	var cell := ada.cell
	for tick in 600:
		await get_tree().physics_frame
	_expect(ada.cell == cell, "and stays there for ten seconds")
	player.position = Vector2(-500, -500)
	for tick in 600:
		await get_tree().physics_frame
	_expect(ada.cell != cell, "then she walks again")
	town.free()


## A villager with no free cell around: how often does the tree look for one?
func _check_closed_in() -> void:
	print("Closed in by walls, for three seconds")
	for wait_first: bool in [true, false]:
		var town := Town.new()
		town.walls = [Vector2i(9, 6), Vector2i(11, 6), Vector2i(10, 5), Vector2i(10, 7)]
		add_child(town)
		var villager := Villager.new()
		villager.town = town
		var count := COUNT_TRIES.new()
		COUNT_TRIES.tries = 0
		var wait := BTWait.new()
		wait.duration = 1.0
		var sequence := BTSequence.new()
		for task: BTTask in ([wait, count] if wait_first else [count, wait]):
			sequence.add_child(task)
		var tree := BehaviorTree.new()
		tree.set_root_task(sequence)
		var bt := BTPlayer.new()
		bt.behavior_tree = tree
		bt.set_scene_root_hint(villager)
		villager.add_child(bt)
		town.add_child(villager)
		for tick in 180:
			await get_tree().physics_frame
		print("  wait %s: %d tries" % ["first" if wait_first else "last", COUNT_TRIES.tries])
		_expect(COUNT_TRIES.tries < 5 if wait_first else COUNT_TRIES.tries > 150, "as expected")
		town.free()


func _check_navigation() -> void:
	print("Walking around a corner with NavigationAgent2D")
	var yard: Node = (load("res://navigation/yard.tscn") as PackedScene).instantiate()
	add_child(yard)
	var walker: Node2D = yard.get_node(^"Walker")
	var cut_the_corner := false
	var ticks := 0
	while walker.position.distance_to(walker.destination) > 12.0 and ticks < 900:
		await get_tree().physics_frame
		cut_the_corner = cut_the_corner or (walker.position.x > 104.0 and walker.position.y < 256.0)
		ticks += 1
	_expect(ticks < 900, "it arrives after %d updates" % ticks)
	_expect(not cut_the_corner, "without cutting the corner")
	yard.free()


func _expect(condition: bool, label: String) -> void:
	print("  %s  %s" % ["PASS" if condition else "FAIL", label])
	if not condition:
		failures += 1
