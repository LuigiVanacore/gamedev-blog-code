class_name Player
extends CharacterBody2D
## Pattern 2: the states choose the velocity, the player moves.


func _ready() -> void:
	# Move after the state has chosen the velocity, not before.
	process_physics_priority = 1


func _physics_process(delta: float) -> void:
	velocity += get_gravity() * delta
	move_and_slide()


## Walks left or right at this speed, or stops when no key is down.
func steer(speed: float) -> void:
	velocity.x = Input.get_axis("left", "right") * speed
	if velocity.x != 0.0:
		$AnimatedSprite2D.flip_h = velocity.x < 0.0


func play(animation: StringName) -> void:
	$AnimatedSprite2D.play(animation)
