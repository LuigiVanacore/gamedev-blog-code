@tool
extends BTCondition

@export_range(0.0, 1.0) var ratio := 0.5


func _generate_name() -> String:
	return "Health at %d%% or less" % roundi(ratio * 100.0)


func _tick(_delta: float) -> Status:
	var boss: Boss = agent
	return SUCCESS if boss.health <= Boss.MAX_HEALTH * ratio else FAILURE
