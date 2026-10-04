extends SceneTree
## Time and memory of 10,000 monsters: a deep copy of the species against a small object.
##   godot --headless --path . --script res://measure.gd

const COUNT := 10_000
const ROUNDS := 9


func _init() -> void:
	var species: Resource = load("res://data/species/fernkit.tres")
	print("Godot %s, %s, %d monsters, best of %d" % [
			Engine.get_version_info().string, OS.get_processor_name(), COUNT, ROUNDS])
	_measure("duplicate()", func() -> Variant: return species.duplicate())
	_measure("duplicate(true)", func() -> Variant: return species.duplicate(true))
	_measure("Monster.new()", func() -> Variant: return Monster.new(species, 5))
	quit()


func _measure(label: String, create: Callable) -> void:
	var best := INF
	var bytes := 0
	for i in ROUNDS:
		var list: Array = []
		list.resize(COUNT)
		var memory := OS.get_static_memory_usage()
		var start := Time.get_ticks_usec()
		for j in COUNT:
			list[j] = create.call()
		best = minf(best, Time.get_ticks_usec() - start)
		bytes = OS.get_static_memory_usage() - memory
	print("  %-16s %6.2f us each, %5d bytes each" % [label, best / COUNT, bytes / COUNT])
