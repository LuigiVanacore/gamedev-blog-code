extends Node
## Owns the current day and time. Everything else listens.
##
## The clock runs only when nobody holds it: a dialogue, a menu and a fade can all hold it
## at once, each with its own reason, and time restarts when the last one lets go.

signal minute_passed(minute: int)
signal day_ended(day: int)
signal day_started(day: int)

const DAY_START := 6 * 60
const DAY_END := 24 * 60
const SECONDS_PER_MINUTE := 0.6

## Counts from 1 and never resets.
var day := 1
## Minutes since midnight.
var minute := DAY_START

var _elapsed := 0.0
var _holds: Dictionary[StringName, bool] = {}


func _ready() -> void:
	hold(&"no_game")


func _process(delta: float) -> void:
	if is_held():
		return
	_elapsed += delta
	while _elapsed >= SECONDS_PER_MINUTE and not is_held():
		_elapsed -= SECONDS_PER_MINUTE
		advance(1)


func hold(reason: StringName) -> void:
	_holds[reason] = true


func release(reason: StringName) -> void:
	_holds.erase(reason)


func is_held() -> bool:
	return not _holds.is_empty()


## One minute at a time, so that no listener misses one.
func advance(minutes: int) -> void:
	for i in minutes:
		if minute >= DAY_END:
			return
		minute += 1
		minute_passed.emit(minute)


func end_day() -> void:
	day_ended.emit(day)
	day += 1
	minute = DAY_START
	_elapsed = 0.0
	day_started.emit(day)


func new_game() -> void:
	day = 1
	minute = DAY_START
	_elapsed = 0.0
	_holds.clear()
