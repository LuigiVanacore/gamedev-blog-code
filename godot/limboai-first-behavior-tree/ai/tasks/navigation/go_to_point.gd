@tool
extends BTAction
## Follows the path of the NavigationAgent2D until the end.


func _generate_name() -> String:
	return "Go to the point"


func _enter() -> void:
	var walker: Walker = agent
	walker.navigation.target_position = walker.destination


func _tick(delta: float) -> Status:
	var walker: Walker = agent
	if walker.navigation.is_navigation_finished():
		return SUCCESS
	walker.step(delta)
	return RUNNING
