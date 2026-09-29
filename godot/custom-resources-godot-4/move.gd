class_name Move
extends Resource
## Something a monster can do in battle. Shared by every monster that knows it:
## how many uses are left is stored in [MoveSlot].

@export var id: StringName
@export var display_name: String
@export_range(0, 200) var power := 40
@export_range(1, 50) var max_uses := 20
