class_name TurnAI
extends Node
## Runs a behavior tree once per turn and returns the command it chose.


func choose(tree: BehaviorTree, snapshot: Snapshot, rng: RandomNumberGenerator) -> Command:
	var board := Blackboard.new()
	board.set_var(&"snapshot", snapshot)
	board.set_var(&"rng", rng)
	board.set_var(&"command", null)
	var instance := tree.instantiate(self, board, self, self)
	if instance.update(0.0) == BTTask.RUNNING:
		push_error("A turn-based tree must finish in one update")
	var command: Command = board.get_var(&"command")
	# A tree that finds nothing to do must not stop the battle.
	return command if command else snapshot.commands[0]
