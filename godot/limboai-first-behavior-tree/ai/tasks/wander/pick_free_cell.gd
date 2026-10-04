@tool
extends BTAction
## Chooses a free cell next to the villager and leaves it on the blackboard.

const DIRECTIONS: Array[Vector2i] = [
	Vector2i.UP, Vector2i.DOWN, Vector2i.LEFT, Vector2i.RIGHT,
]


func _generate_name() -> String:
	return "Pick a free cell"


func _tick(_delta: float) -> Status:
	var villager: Villager = agent
	var directions := DIRECTIONS.duplicate()
	directions.shuffle()
	for direction in directions:
		var target: Vector2i = villager.cell + direction
		if villager.can_walk_to(target):
			blackboard.set_var(&"target_cell", target)
			return SUCCESS
	return FAILURE
