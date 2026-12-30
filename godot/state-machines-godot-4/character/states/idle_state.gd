extends PlayerState


func enter(_previous: StringName) -> void:
	player.velocity.x = 0.0
	player.play(&"idle")


func physics_update(_delta: float) -> void:
	if not player.is_on_floor():
		transitioned.emit(&"Fall")
	elif Input.is_action_just_pressed("jump"):
		transitioned.emit(&"Jump")
	elif Input.get_axis("left", "right") != 0.0:
		transitioned.emit(&"Run")
