class_name PlayerState
extends State
## Gives the states of the player a typed way to reach it.

var player: Player:
	get:
		return owner_node as Player
