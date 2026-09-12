extends Node
## Owns the current day and time. Everything else listens.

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


func _process(delta: float) -> void:
	_elapsed += delta
	while _elapsed >= SECONDS_PER_MINUTE:
		_elapsed -= SECONDS_PER_MINUTE
		advance(1)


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
