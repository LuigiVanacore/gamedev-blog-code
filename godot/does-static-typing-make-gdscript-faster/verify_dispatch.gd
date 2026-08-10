extends SceneTree
##
## Isolated re-test of the dispatch results, with the order interleaved and
## reversed. If "Callable is faster than a direct call" is an ordering artifact,
## it disappears here.
##

const CALL_ITERS := 1_000_000
const ROUNDS := 7

signal ping(value: int)

var sink_int: int = 0


func _initialize() -> void:
	print("Godot %s — dispatch verification" % Engine.get_version_info().string)
	print("Interleaved A/B/A/B, best-of-%d each, %d invocations per run" % [ROUNDS, CALL_ITERS])
	print("")

	ping.connect(_on_ping)

	var best_direct: int = 1 << 60
	var best_callable: int = 1 << 60
	var best_signal: int = 1 << 60

	# Warm everything before measuring anything.
	_direct()
	_callable()
	_signal()

	# Interleave: any drift in machine state hits all three equally.
	for r in ROUNDS:
		# Reversed order relative to the first benchmark: signal, callable, direct.
		var t0 := Time.get_ticks_usec()
		_signal()
		best_signal = mini(best_signal, Time.get_ticks_usec() - t0)

		t0 = Time.get_ticks_usec()
		_callable()
		best_callable = mini(best_callable, Time.get_ticks_usec() - t0)

		t0 = Time.get_ticks_usec()
		_direct()
		best_direct = mini(best_direct, Time.get_ticks_usec() - t0)

	print("    direct method call     %9.3f ms" % (best_direct / 1000.0))
	print("    Callable.call()        %9.3f ms   (%.2fx vs direct)" % [
		best_callable / 1000.0, float(best_direct) / float(best_callable)])
	print("    signal emit            %9.3f ms   (%.2fx vs direct)" % [
		best_signal / 1000.0, float(best_direct) / float(best_signal)])
	print("")

	# Control: an empty loop, to show how much of the above is loop overhead.
	var best_empty: int = 1 << 60
	_empty()
	for r in ROUNDS:
		var t0 := Time.get_ticks_usec()
		_empty()
		best_empty = mini(best_empty, Time.get_ticks_usec() - t0)
	print("    empty loop (control)   %9.3f ms" % (best_empty / 1000.0))
	print("")
	print("    net cost per invocation, loop overhead subtracted:")
	print("      direct    %6.3f us" % ((best_direct - best_empty) / float(CALL_ITERS)))
	print("      Callable  %6.3f us" % ((best_callable - best_empty) / float(CALL_ITERS)))
	print("      signal    %6.3f us" % ((best_signal - best_empty) / float(CALL_ITERS)))

	print("")
	print("[sink %d]" % sink_int)
	quit()


func _on_ping(value: int) -> void:
	sink_int += value


func _direct() -> void:
	var i: int = 0
	while i < CALL_ITERS:
		_on_ping(1)
		i += 1


func _callable() -> void:
	var c: Callable = _on_ping
	var i: int = 0
	while i < CALL_ITERS:
		c.call(1)
		i += 1


func _signal() -> void:
	var i: int = 0
	while i < CALL_ITERS:
		ping.emit(1)
		i += 1


func _empty() -> void:
	var i: int = 0
	while i < CALL_ITERS:
		sink_int += 1
		i += 1
