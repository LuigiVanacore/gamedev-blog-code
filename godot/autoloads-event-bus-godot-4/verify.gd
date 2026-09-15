extends Node
## Checks every claim of the article.
##   godot --headless --path . --import
##   godot --headless --path .

const Listener := preload("res://checks/listener.gd")
const LISTENER_SCENE := preload("res://checks/listener.tscn")

var failures := 0


func _ready() -> void:
	print("Godot %s, autoload checks" % Engine.get_version_info().string)
	_check_order()
	_check_clock()
	await _check_listeners()
	await _check_state_survives()
	await _check_tree_pause()
	_check_static_class()
	print("%d failed" % failures)
	get_tree().quit(1 if failures > 0 else 0)


func _check_order() -> void:
	_expect(First.second_exists, "an autoload can see one listed after it")
	_expect(not First.second_was_ready, "but the later one has not run _ready() yet")
	_expect(Second.is_loaded, "all autoloads are ready before the first scene")
	_expect(GameClock.get_parent() == get_tree().root, "autoloads are children of the root")


func _check_clock() -> void:
	GameClock.new_game()
	GameClock.hold(&"dialogue")
	GameClock.hold(&"menu")
	GameClock.release(&"menu")
	_expect(GameClock.is_held(), "closing the menu leaves the dialogue holding the clock")
	GameClock.release(&"dialogue")
	_expect(not GameClock.is_held(), "the clock restarts when the last reason is gone")
	GameClock.release(&"dialogue")
	_expect(not GameClock.is_held(), "releasing twice is harmless")
	GameClock.hold(&"no_game")


## Three visits to the same map, then one notice.
func _check_listeners() -> void:
	for visit in 3:
		var map := LISTENER_SCENE.instantiate()
		add_child(map)
		await get_tree().process_frame
		map.queue_free()
		await get_tree().process_frame
	print("  connections left after 3 freed scenes: %d" % EventBus.notice_requested.get_connections().size())
	EventBus.notice_requested.emit("Saved.")
	print("  method %d, lambda %d, lambda using a member %d" % [
			Listener.by_method, Listener.by_lambda, Listener.by_lambda_with_self])
	_expect(Listener.by_method == 0, "methods of a freed scene are disconnected")
	_expect(Listener.by_lambda == 3, "a lambda that uses no member keeps running, once per visit")
	_expect(Listener.by_lambda_with_self == 0, "a lambda that uses a member stops")


func _check_state_survives() -> void:
	GameClock.new_game()
	GameClock.end_day()
	var map := LISTENER_SCENE.instantiate()
	add_child(map)
	map.queue_free()
	await get_tree().process_frame
	_expect(GameClock.day == 2, "the day survives a change of map")
	GameClock.new_game()
	_expect(GameClock.day == 1, "and goes back to 1 only if somebody resets it")


## Pausing the tree stops the autoloads too.
func _check_tree_pause() -> void:
	process_mode = Node.PROCESS_MODE_ALWAYS
	GameClock.new_game()
	get_tree().paused = true
	var before := GameClock._elapsed
	for i in 5:
		await get_tree().process_frame
	_expect(GameClock._elapsed == before, "get_tree().paused stops an autoload")
	get_tree().paused = false
	for i in 5:
		await get_tree().process_frame
	_expect(GameClock._elapsed > before, "which starts again with the tree")


func _check_static_class() -> void:
	Wallet.coins += 5
	_expect(Wallet.coins == 5 and Wallet.change_for(3, 10) == 7,
			"static members work without an autoload")


func _expect(condition: bool, label: String) -> void:
	print("  %s  %s" % ["PASS" if condition else "FAIL", label])
	if not condition:
		failures += 1
