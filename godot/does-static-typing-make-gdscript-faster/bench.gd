extends Node
## Runs every case in turns, in a new order each time, and prints nanoseconds per iteration:
## the fastest round, the middle one and the slowest.
##   godot --headless --path .
##   godot --headless --path . -- 21        (more rounds)

const NAMES: Array[StringName] = [
	&"empty_loop", &"locals_untyped", &"locals_typed", &"locals_inferred",
	&"vector_untyped", &"vector_typed", &"call_untyped", &"call_typed",
	&"array_untyped", &"array_typed", &"array_packed",
	&"for_untyped", &"for_typed", &"for_packed",
	&"dictionary_untyped", &"dictionary_typed",
	&"property_untyped", &"property_typed", &"method_untyped", &"method_typed",
	&"node_property_untyped", &"node_property_typed",
	&"node_cached", &"node_dollar", &"node_string", &"node_variable",
	&"dispatch_call", &"dispatch_callable", &"dispatch_signal", &"dispatch_signal_three",
]

@onready var cases: Cases = $Cases


func _ready() -> void:
	var arguments := OS.get_cmdline_user_args()
	var rounds := int(arguments[0]) if arguments else 15
	print("Godot %s, %s build, %s, %d rounds" % [
			Engine.get_version_info().string, "debug" if OS.is_debug_build() else "release",
			OS.get_processor_name(), rounds])

	var times: Dictionary[StringName, PackedFloat64Array] = {}
	for case_name in NAMES:
		times[case_name] = PackedFloat64Array()
		cases.call(case_name)  # The first run is a warm-up and is not counted.

	var order := NAMES.duplicate()
	for i in rounds:
		order.shuffle()
		for case_name in order:
			var start := Time.get_ticks_usec()
			cases.call(case_name)
			var elapsed := Time.get_ticks_usec() - start
			times[case_name].append(elapsed * 1000.0 / Cases.ITERATIONS)

	for case_name in NAMES:
		var sorted := times[case_name]
		sorted.sort()
		@warning_ignore("integer_division")
		print("%-24s %7.1f %7.1f %7.1f" % [case_name, sorted[0], sorted[rounds / 2], sorted[-1]])
	get_tree().quit()
