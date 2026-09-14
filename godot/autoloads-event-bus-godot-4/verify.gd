extends Node
## Checks every claim of the article.
##   godot --headless --path . --import
##   godot --headless --path .


var failures := 0


func _ready() -> void:
	print("Godot %s, autoload checks" % Engine.get_version_info().string)
	_check_order()
	_check_clock()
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


func _expect(condition: bool, label: String) -> void:
	print("  %s  %s" % ["PASS" if condition else "FAIL", label])
	if not condition:
		failures += 1
