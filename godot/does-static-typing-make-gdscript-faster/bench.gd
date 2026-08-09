extends SceneTree
##
## GDScript microbenchmarks. Run headless:
##   godot --headless --path . --script res://bench.gd
##
## Reports the BEST of N repetitions for each case. Best-of is the right
## statistic here: it filters scheduler noise, and we are comparing the cost of
## the code itself, not the machine's background load.
##

const REPS := 9
const MATH_ITERS := 2_000_000
const ARRAY_SIZE := 1_000_000
const CALL_ITERS := 1_000_000

signal ping(value: int)

var sink: float = 0.0
var sink_int: int = 0

var arr_untyped: Array = []
var arr_typed: Array[float] = []
var arr_packed: PackedFloat32Array = PackedFloat32Array()

var probe_node: Node = null


func _initialize() -> void:
	var v := Engine.get_version_info()
	print("Godot %s | %s" % [v.string, OS.get_name()])
	print("CPU: %s (%d threads)" % [OS.get_processor_name(), OS.get_processor_count()])
	print("")

	_setup_arrays()
	_setup_nodes()

	_section("1. Static typing — arithmetic loop (%s iterations)" % _thousands(MATH_ITERS))
	_measure("untyped variables", func(): _math_untyped())
	_measure("typed variables", func(): _math_typed())

	_section("2. Static typing — function calls (%s calls)" % _thousands(CALL_ITERS))
	_measure("untyped signature", func(): _calls_untyped())
	_measure("typed signature", func(): _calls_typed())

	_section("3. Array iteration (%s elements)" % _thousands(ARRAY_SIZE))
	_measure("Array (untyped)", func(): _sum_untyped())
	_measure("Array[float] (typed)", func(): _sum_typed())
	_measure("PackedFloat32Array", func(): _sum_packed())

	_section("4. Dispatch (%s invocations)" % _thousands(CALL_ITERS))
	_measure("direct method call", func(): _dispatch_direct())
	_measure("Callable.call()", func(): _dispatch_callable())
	_measure("signal emit, 1 listener", func(): _dispatch_signal())
	_measure("signal emit, 3 listeners", func(): _dispatch_signal_3())

	_section("5. Node access (%s lookups)" % _thousands(CALL_ITERS))
	_measure("cached reference", func(): _node_cached())
	_measure("get_node(^\"Probe\")", func(): _node_get_node())
	_measure("get_node(\"Probe\") string", func(): _node_get_node_string())

	print("")
	print("[sink %f %d]" % [sink, sink_int])
	quit()


# ── 1. arithmetic ────────────────────────────────────────────

func _math_untyped() -> void:
	var acc = 0.0
	var i = 0
	while i < MATH_ITERS:
		acc += i * 0.5
		i += 1
	sink = acc


func _math_typed() -> void:
	var acc: float = 0.0
	var i: int = 0
	while i < MATH_ITERS:
		acc += i * 0.5
		i += 1
	sink = acc


# ── 2. function call overhead ────────────────────────────────

func _add_untyped(a, b):
	return a + b


func _add_typed(a: float, b: float) -> float:
	return a + b


func _calls_untyped() -> void:
	var acc = 0.0
	var i = 0
	while i < CALL_ITERS:
		acc = _add_untyped(acc, 1.0)
		i += 1
	sink = acc


func _calls_typed() -> void:
	var acc: float = 0.0
	var i: int = 0
	while i < CALL_ITERS:
		acc = _add_typed(acc, 1.0)
		i += 1
	sink = acc


# ── 3. arrays ────────────────────────────────────────────────

func _setup_arrays() -> void:
	arr_untyped.resize(ARRAY_SIZE)
	arr_typed.resize(ARRAY_SIZE)
	arr_packed.resize(ARRAY_SIZE)
	for i in ARRAY_SIZE:
		arr_untyped[i] = float(i)
		arr_typed[i] = float(i)
		arr_packed[i] = float(i)


func _sum_untyped() -> void:
	var acc = 0.0
	var a = arr_untyped
	var n = a.size()
	var i = 0
	while i < n:
		acc += a[i]
		i += 1
	sink = acc


func _sum_typed() -> void:
	var acc: float = 0.0
	var a: Array[float] = arr_typed
	var n: int = a.size()
	var i: int = 0
	while i < n:
		acc += a[i]
		i += 1
	sink = acc


func _sum_packed() -> void:
	var acc: float = 0.0
	var a: PackedFloat32Array = arr_packed
	var n: int = a.size()
	var i: int = 0
	while i < n:
		acc += a[i]
		i += 1
	sink = acc


# ── 4. dispatch ──────────────────────────────────────────────

func _on_ping(value: int) -> void:
	sink_int += value


func _on_ping_b(value: int) -> void:
	sink_int += value


func _on_ping_c(value: int) -> void:
	sink_int += value


func _dispatch_direct() -> void:
	var i: int = 0
	while i < CALL_ITERS:
		_on_ping(1)
		i += 1


func _dispatch_callable() -> void:
	var c: Callable = _on_ping
	var i: int = 0
	while i < CALL_ITERS:
		c.call(1)
		i += 1


func _dispatch_signal() -> void:
	if not ping.is_connected(_on_ping):
		ping.connect(_on_ping)
	_disconnect_extra()
	var i: int = 0
	while i < CALL_ITERS:
		ping.emit(1)
		i += 1


func _dispatch_signal_3() -> void:
	if not ping.is_connected(_on_ping):
		ping.connect(_on_ping)
	if not ping.is_connected(_on_ping_b):
		ping.connect(_on_ping_b)
	if not ping.is_connected(_on_ping_c):
		ping.connect(_on_ping_c)
	var i: int = 0
	while i < CALL_ITERS:
		ping.emit(1)
		i += 1


func _disconnect_extra() -> void:
	if ping.is_connected(_on_ping_b):
		ping.disconnect(_on_ping_b)
	if ping.is_connected(_on_ping_c):
		ping.disconnect(_on_ping_c)


# ── 5. node access ───────────────────────────────────────────

func _setup_nodes() -> void:
	probe_node = Node.new()
	probe_node.name = "Probe"
	root.add_child(probe_node)


func _node_cached() -> void:
	var n: Node = probe_node
	var i: int = 0
	while i < CALL_ITERS:
		sink_int += n.get_instance_id() & 1
		i += 1


func _node_get_node() -> void:
	var i: int = 0
	while i < CALL_ITERS:
		sink_int += root.get_node(^"Probe").get_instance_id() & 1
		i += 1


func _node_get_node_string() -> void:
	var i: int = 0
	while i < CALL_ITERS:
		sink_int += root.get_node("Probe").get_instance_id() & 1
		i += 1


# ── harness ──────────────────────────────────────────────────

var _section_first: float = 0.0


func _section(title: String) -> void:
	print(title)
	_section_first = 0.0


func _measure(label: String, fn: Callable) -> void:
	fn.call() # warmup

	var best: int = 1 << 60
	for r in REPS:
		var t0: int = Time.get_ticks_usec()
		fn.call()
		var dt: int = Time.get_ticks_usec() - t0
		if dt < best:
			best = dt

	var ms: float = best / 1000.0
	if _section_first == 0.0:
		_section_first = ms
		print("    %-28s %9.3f ms   (baseline)" % [label, ms])
	else:
		var ratio: float = _section_first / ms
		var tag: String = "%.2fx faster" % ratio if ratio >= 1.0 else "%.2fx slower" % (1.0 / ratio)
		print("    %-28s %9.3f ms   %s" % [label, ms, tag])


func _thousands(n: int) -> String:
	var s := str(n)
	var out := ""
	var c := 0
	for i in range(s.length() - 1, -1, -1):
		out = s[i] + out
		c += 1
		if c % 3 == 0 and i > 0:
			out = "," + out
	return out
