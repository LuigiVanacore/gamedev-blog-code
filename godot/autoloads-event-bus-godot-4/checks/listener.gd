extends Node
## A scene that listens to the bus in three ways.

static var by_method := 0
static var by_lambda := 0
static var by_lambda_with_self := 0

var _notices := 0


func _ready() -> void:
	EventBus.notice_requested.connect(_on_notice_requested)
	EventBus.notice_requested.connect(func(_text: String) -> void: by_lambda += 1)
	EventBus.notice_requested.connect(func(_text: String) -> void:
		_notices += 1
		by_lambda_with_self += 1)


func _on_notice_requested(_text: String) -> void:
	by_method += 1
