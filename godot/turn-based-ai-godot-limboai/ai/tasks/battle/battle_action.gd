@tool
class_name BattleAction
extends BTAction
## Base of the tasks that choose a command.

var snapshot: Snapshot:
	get:
		return blackboard.get_var(&"snapshot")

var rng: RandomNumberGenerator:
	get:
		return blackboard.get_var(&"rng")


## Fails when there is no command, so the tree tries something else.
func choose(command: Command) -> Status:
	if command == null:
		return FAILURE
	blackboard.set_var(&"command", command)
	return SUCCESS
