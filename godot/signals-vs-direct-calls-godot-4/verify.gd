extends Node
## Checks what the article says about connections.
##   godot --headless --path .
##
## Two of the checks print an error on purpose.

signal health_changed(current: int, maximum: int)
signal hit(amount: int)
signal level_loaded

var failures := 0
var health := 100
var calls := 0
var order: Array[String] = []


func _ready() -> void:
	print("Godot %s, signal checks" % Engine.get_version_info().string)
	_check_types()
	_check_same_method_twice()
	_check_lambda_twice()
	_check_one_shot()
	_check_freed_listener()
	_check_order()
	print("%d failed" % failures)
	get_tree().quit(1 if failures > 0 else 0)


func _check_types() -> void:
	print("A handler with the wrong type")
	var error := health_changed.connect(_on_wrong_type)
	_expect(error == OK, "connect() accepts it")
	health_changed.emit(50, 100)
	_expect(calls == 0, "the handler never runs (error above expected)")
	health_changed.disconnect(_on_wrong_type)


func _check_same_method_twice() -> void:
	print("The same method, connected twice")
	calls = 0
	health_changed.connect(_on_health_changed)
	var error := health_changed.connect(_on_health_changed)
	_expect(error != OK, "the second connect() is refused (error above expected)")
	health_changed.emit(50, 100)
	_expect(calls == 1, "the handler runs once")
	health_changed.disconnect(_on_health_changed)


func _check_lambda_twice() -> void:
	print("The same lambda, connected twice")
	for i in 2:
		hit.connect(func(amount: int) -> void: health -= amount)
	hit.emit(10)
	_expect(health == 80, "both run: 10 points of damage take away 20")
	_expect(hit.get_connections().size() == 2, "get_connections() shows two listeners")


func _check_one_shot() -> void:
	print("CONNECT_ONE_SHOT")
	calls = 0
	level_loaded.connect(_on_level_loaded, CONNECT_ONE_SHOT)
	level_loaded.emit()
	level_loaded.emit()
	_expect(calls == 1, "the handler runs for the first emit only")
	_expect(level_loaded.get_connections().is_empty(), "and the connection is gone")


func _check_freed_listener() -> void:
	print("A listener that is freed")
	var listener := Node.new()
	level_loaded.connect(listener.queue_free)
	listener.free()
	_expect(level_loaded.get_connections().is_empty(), "its methods are disconnected")


func _check_order() -> void:
	print("Order of the listeners")
	for label: String in ["first", "second", "third"]:
		level_loaded.connect(func() -> void: order.append(label))
	level_loaded.emit()
	_expect(order == ["first", "second", "third"], "they run in the order of connection")


func _on_wrong_type(_current: String, _maximum: int) -> void:
	calls += 1


func _on_health_changed(_current: int, _maximum: int) -> void:
	calls += 1


func _on_level_loaded() -> void:
	calls += 1


func _expect(condition: bool, label: String) -> void:
	print("  %s  %s" % ["PASS" if condition else "FAIL", label])
	if not condition:
		failures += 1
