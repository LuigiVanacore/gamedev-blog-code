extends PlayerState

@export var air_speed := 200.0
@export var jump_velocity := -400.0


func enter(_previous: StringName) -> void:
	player.velocity.y = jump_velocity
	player.play(&"jump")


func physics_update(_delta: float) -> void:
	player.steer(air_speed)
	if player.velocity.y >= 0.0:
		transitioned.emit(&"Fall")
