extends CharacterBody2D
## Pattern 1: one variable, one match. Everything is in this file.

enum Mode { IDLE, RUN, JUMP, FALL }

const SPEED := 200.0
const JUMP_VELOCITY := -400.0

## On the first tick nobody has touched the floor yet.
var mode := Mode.FALL

@onready var sprite: AnimatedSprite2D = $AnimatedSprite2D


func _physics_process(delta: float) -> void:
	match mode:
		Mode.IDLE:
			_idle()
		Mode.RUN:
			_run()
		Mode.JUMP:
			_jump()
		Mode.FALL:
			_fall()

	velocity += get_gravity() * delta
	move_and_slide()


func _idle() -> void:
	velocity.x = 0.0
	if not is_on_floor():
		_change_mode(Mode.FALL)
	elif Input.is_action_just_pressed("jump"):
		_change_mode(Mode.JUMP)
	elif Input.get_axis("left", "right") != 0.0:
		_change_mode(Mode.RUN)


func _run() -> void:
	_steer()
	if not is_on_floor():
		_change_mode(Mode.FALL)
	elif Input.is_action_just_pressed("jump"):
		_change_mode(Mode.JUMP)
	elif is_zero_approx(velocity.x):
		_change_mode(Mode.IDLE)


func _jump() -> void:
	_steer()
	if velocity.y >= 0.0:
		_change_mode(Mode.FALL)


func _fall() -> void:
	_steer()
	if is_on_floor():
		_change_mode(Mode.IDLE if is_zero_approx(velocity.x) else Mode.RUN)


func _steer() -> void:
	velocity.x = Input.get_axis("left", "right") * SPEED
	if velocity.x != 0.0:
		sprite.flip_h = velocity.x < 0.0


func _change_mode(next: Mode) -> void:
	if next == mode:
		return
	mode = next
	match mode:
		Mode.IDLE:
			sprite.play(&"idle")
		Mode.RUN:
			sprite.play(&"run")
		Mode.JUMP:
			velocity.y = JUMP_VELOCITY
			sprite.play(&"jump")
		Mode.FALL:
			sprite.play(&"fall")
