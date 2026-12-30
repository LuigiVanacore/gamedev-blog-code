class_name Command
extends RefCounted
## What a fighter does in one turn: a move, or a potion when move is null.

var move: Move


static func attack(p_move: Move) -> Command:
	var command := Command.new()
	command.move = p_move
	return command


static func potion() -> Command:
	return Command.new()


func label() -> String:
	return move.name if move else "Potion"
