@tool
extends BTCondition

@export_range(0.0, 1.0) var ratio := 0.35


func _generate_name() -> String:
	return "HP below %d%%" % roundi(ratio * 100.0)


func _tick(_delta: float) -> Status:
	var snapshot: Snapshot = blackboard.get_var(&"snapshot")
	return SUCCESS if snapshot.me.hp < Fighter.MAX_HP * ratio else FAILURE
