extends Node
## Checks what the article says about connections.
##   godot --headless --path .
##
## Two of the checks print an error on purpose.

signal health_changed(current: int, maximum: int)

var failures := 0
var calls := 0


func _ready() -> void:
	print("Godot %s, signal checks" % Engine.get_version_info().string)
	_check_types()
	_check_same_method_twice()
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


func _on_wrong_type(_current: String, _maximum: int) -> void:
	calls += 1


func _on_health_changed(_current: int, _maximum: int) -> void:
	calls += 1


func _expect(condition: bool, label: String) -> void:
	print("  %s  %s" % ["PASS" if condition else "FAIL", label])
	if not condition:
		failures += 1
