class_name State
extends Node
##
## Base class for every state. A state is a Node, so it lives in the scene tree
## as a child of the StateMachine and can hold its own exported settings.
##

## Emitted when this state decides the machine should move elsewhere.
signal transitioned(to: StringName)

## The node this state acts on — usually the character. Injected by the machine.
var owner_node: Node = null


func enter(_previous: StringName) -> void:
	pass


func exit() -> void:
	pass


func update(_delta: float) -> void:
	pass


func physics_update(_delta: float) -> void:
	pass


func handle_input(_event: InputEvent) -> void:
	pass
