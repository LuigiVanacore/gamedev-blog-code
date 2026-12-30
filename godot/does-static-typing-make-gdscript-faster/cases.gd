class_name Cases
extends Node
## One function for each case. Every one repeats a single thing ITERATIONS times.

signal ping(value: int)
signal ping_three(value: int)

const ITERATIONS := 200_000

## Results go here, so that no loop is useless.
var sink = 0.0
var total := 0

var untyped_array = []
var typed_array: Array[float] = []
var packed_array := PackedFloat32Array()
var untyped_dictionary = {}
var typed_dictionary: Dictionary[StringName, int] = {}
var enemy := Enemy.new()
var probe := Node2D.new()


func _ready() -> void:
	for i in ITERATIONS:
		untyped_array.append(float(i))
		typed_array.append(float(i))
		packed_array.append(float(i))
	untyped_dictionary[&"coins"] = 0
	typed_dictionary[&"coins"] = 0
	probe.name = "Probe"
	add_child(probe)
	ping.connect(_on_ping)
	ping_three.connect(_on_ping)
	ping_three.connect(_on_ping_b)
	ping_three.connect(_on_ping_c)


## An empty loop. What the other cases cost on top of this is the thing they measure.
func empty_loop() -> void:
	var i: int = 0
	while i < ITERATIONS:
		i += 1


func locals_untyped() -> void:
	var sum = 0.0
	var i = 0
	while i < ITERATIONS:
		sum += i * 0.5
		i += 1
	sink = sum


func locals_typed() -> void:
	var sum: float = 0.0
	var i: int = 0
	while i < ITERATIONS:
		sum += i * 0.5
		i += 1
	sink = sum


func locals_inferred() -> void:
	var sum := 0.0
	var i := 0
	while i < ITERATIONS:
		sum += i * 0.5
		i += 1
	sink = sum


func vector_untyped() -> void:
	var position = Vector2.ZERO
	var velocity = Vector2(1.0, 0.5)
	for i in ITERATIONS:
		position += velocity * 0.016
	sink = position


func vector_typed() -> void:
	var position := Vector2.ZERO
	var velocity := Vector2(1.0, 0.5)
	for i in ITERATIONS:
		position += velocity * 0.016
	sink = position


func _add_untyped(a, b):
	return a + b


func _add_typed(a: float, b: float) -> float:
	return a + b


func call_untyped() -> void:
	var sum = 0.0
	for i in ITERATIONS:
		sum = _add_untyped(sum, 1.0)
	sink = sum


func call_typed() -> void:
	var sum := 0.0
	for i in ITERATIONS:
		sum = _add_typed(sum, 1.0)
	sink = sum


func array_untyped() -> void:
	var values = untyped_array
	var sum = 0.0
	for i in ITERATIONS:
		sum += values[i]
	sink = sum


func array_typed() -> void:
	var values: Array[float] = typed_array
	var sum := 0.0
	for i in ITERATIONS:
		sum += values[i]
	sink = sum


func array_packed() -> void:
	var values: PackedFloat32Array = packed_array
	var sum := 0.0
	for i in ITERATIONS:
		sum += values[i]
	sink = sum


func for_untyped() -> void:
	var values = untyped_array
	var sum = 0.0
	for value in values:
		sum += value
	sink = sum


func for_typed() -> void:
	var values: Array[float] = typed_array
	var sum := 0.0
	for value in values:
		sum += value
	sink = sum


func for_packed() -> void:
	var values: PackedFloat32Array = packed_array
	var sum := 0.0
	for value in values:
		sum += value
	sink = sum


func dictionary_untyped() -> void:
	var purse = untyped_dictionary
	for i in ITERATIONS:
		purse[&"coins"] += 1


func dictionary_typed() -> void:
	var purse: Dictionary[StringName, int] = typed_dictionary
	for i in ITERATIONS:
		purse[&"coins"] += 1


func property_untyped() -> void:
	var target = enemy
	for i in ITERATIONS:
		target.health -= 1


func property_typed() -> void:
	var target: Enemy = enemy
	for i in ITERATIONS:
		target.health -= 1


func method_untyped() -> void:
	var target = enemy
	for i in ITERATIONS:
		target.hit(1)


func method_typed() -> void:
	var target: Enemy = enemy
	for i in ITERATIONS:
		target.hit(1)


func node_property_untyped() -> void:
	var node = probe
	for i in ITERATIONS:
		total += node.z_index


func node_property_typed() -> void:
	var node: Node2D = probe
	for i in ITERATIONS:
		total += node.z_index


func node_cached() -> void:
	for i in ITERATIONS:
		total += probe.z_index


func node_dollar() -> void:
	for i in ITERATIONS:
		total += $Probe.z_index


func node_string() -> void:
	for i in ITERATIONS:
		total += get_node("Probe").z_index


func node_variable() -> void:
	var path := "Probe"
	for i in ITERATIONS:
		total += get_node(path).z_index


func _on_ping(value: int) -> void:
	total += value


func _on_ping_b(value: int) -> void:
	total += value


func _on_ping_c(value: int) -> void:
	total += value


func dispatch_call() -> void:
	for i in ITERATIONS:
		_on_ping(1)


func dispatch_callable() -> void:
	var callable := _on_ping
	for i in ITERATIONS:
		callable.call(1)


func dispatch_signal() -> void:
	for i in ITERATIONS:
		ping.emit(1)


func dispatch_signal_three() -> void:
	for i in ITERATIONS:
		ping_three.emit(1)
