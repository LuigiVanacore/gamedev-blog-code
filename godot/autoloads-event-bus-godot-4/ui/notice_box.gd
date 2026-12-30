extends PanelContainer
## Shows one notice at a time. The others wait for their turn.

var _queue: Array[String] = []

@onready var label: Label = $Label
@onready var timer: Timer = $Timer


func _ready() -> void:
	hide()
	timer.timeout.connect(_show_next)
	EventBus.notice_requested.connect(_on_notice_requested)


func _on_notice_requested(text: String) -> void:
	_queue.append(text)
	if not visible:
		_show_next()


func _show_next() -> void:
	if _queue.is_empty():
		hide()
		return
	label.text = _queue.pop_front()
	show()
	timer.start()
