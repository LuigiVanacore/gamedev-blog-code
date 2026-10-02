class_name BadStats
extends Resource
## The mistake of the article: the maximum and the current value in the same shared file.

@export var max_hp := 45
@export var current_hp := 45
@export var statuses: Array[StringName]
@export var resistances: Dictionary[StringName, float]
@export var move: Move
@export var bonus: LearnedMove
## Not exported on purpose.
var poisoned := false
