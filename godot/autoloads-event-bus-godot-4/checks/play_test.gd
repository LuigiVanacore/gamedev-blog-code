extends Node
## Plays the example by pressing its buttons.
##   godot --headless --path . res://checks/play_test.tscn

var failures := 0


func _ready() -> void:
	# Leave the scene, or the first change of map would free the test.
	get_tree().current_scene = null
	reparent.call_deferred(get_tree().root)
	_run.call_deferred()


func _run() -> void:
	print("Godot %s, playing the example" % Engine.get_version_info().string)
	get_tree().change_scene_to_file("res://maps/title.tscn")
	await get_tree().scene_changed
	_expect(GameClock.is_held(), "no time passes on the title screen")

	await _press("NewGame", "Field")
	_expect(_status() == "Day 1   06:00   10 coins", "a new game starts from the beginning")
	await get_tree().create_timer(1.3).timeout
	_expect(GameClock.minute == GameClock.DAY_START + 2, "one minute every 0.6 seconds")

	for i in 3:
		_button("TurnipStall")._pressed()
	EventBus.notice_requested.emit("Your bag is empty.")
	var box := get_tree().current_scene.get_node("Hud/NoticeBox")
	var seen: Array[String] = []
	while box.visible:
		seen.append(box.label.text)
		await box.timer.timeout
		await get_tree().process_frame
	print("  notices, in order: %s" % ", ".join(seen))
	_expect(seen.size() == 4 and seen[3] == "Your bag is empty.", "four notices, one after the other")
	_expect(_status().ends_with("25 coins"), "the HUD follows the coins")

	var before := GameClock.minute
	var elapsed := GameClock._elapsed
	await _press("Door", "House", true)
	_expect(GameClock.minute == before and GameClock._elapsed == elapsed, "no time passes behind the fade")
	_expect(GameState.coins == 25, "the coins survive the change of map")
	_expect(not SceneRouter.shade.visible, "the shade does not stay over the buttons")

	_button("Bed")._pressed()
	await GameClock.day_started
	await get_tree().create_timer(0.5).timeout
	_expect(_status().begins_with("Day 2   06:00"), "sleeping starts the next day")
	_expect(get_tree().current_scene.get_node("Hud/NoticeBox").label.text == "Day 2. Good morning.",
			"and the bed knows nothing about the message box")

	await _press("Quit", "Title")
	_expect(GameState.coins == 25 and GameClock.is_held(), "back on the title, the old coins are still there")
	await _press("NewGame", "Field")
	_expect(_status() == "Day 1   06:00   10 coins", "new_game() is what removes them")
	print("  connections of the bus after 5 maps: notice %d, coins %d" % [
			EventBus.notice_requested.get_connections().size(),
			GameState.coins_changed.get_connections().size()])
	_expect(EventBus.notice_requested.get_connections().size() == 1, "only the open map listens")
	_expect(GameState.coins_changed.get_connections().size() == 1, "also with unbind()")

	GameManager.coins += 7
	_expect(GameState.coins == 17, "the old name forwards to the new place")

	print("%d failed" % failures)
	get_tree().quit(1 if failures > 0 else 0)


func _button(path: String) -> Button:
	return get_tree().current_scene.get_node(path)


## Presses a door and waits for the end of the fade. With `twice`, touches it again at once.
func _press(path: String, scene: String, twice := false) -> void:
	var button := _button(path)
	if button.has_method("_pressed"):
		button.call("_pressed")
		if twice:
			button.call("_pressed")
	else:
		button.pressed.emit()
	await get_tree().scene_changed
	while SceneRouter._busy:
		await get_tree().process_frame
	_expect(get_tree().current_scene.name == scene, "%s opens %s" % [path, scene])


func _status() -> String:
	return get_tree().current_scene.get_node("Hud/Status").text


func _expect(condition: bool, label: String) -> void:
	print("  %s  %s" % ["PASS" if condition else "FAIL", label])
	if not condition:
		failures += 1
