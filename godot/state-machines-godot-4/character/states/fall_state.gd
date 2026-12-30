extends PlayerState

@export var air_speed := 200.0


func enter(_previous: StringName) -> void:
	player.play(&"fall")


func physics_update(_delta: float) -> void:
	player.steer(air_speed)
	if player.is_on_floor():
		transitioned.emit(&"Idle" if is_zero_approx(player.velocity.x) else &"Run")
