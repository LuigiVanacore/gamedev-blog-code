extends Node2D
## The version with calls only. It works in one scene and breaks in every other.

var health := 30


func take_damage(amount: int) -> void:
	health -= amount
	$HealthBar.value = health
	if health <= 0:
		get_node(^"/root/Arena/HUD").add_score(10)
		get_node(^"/root/Arena").enemies_left -= 1
		queue_free()
