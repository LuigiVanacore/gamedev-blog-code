extends PlayerState

@export var speed := 200.0


func enter(_previous: StringName) -> void:
	player.play(&"run")


func physics_update(_delta: float) -> void:
	player.steer(speed)
	if not player.is_on_floor():
		transitioned.emit(&"Fall")
	elif Input.is_action_just_pressed("jump"):
		transitioned.emit(&"Jump")
	elif is_zero_approx(player.velocity.x):
		transitioned.emit(&"Idle")
