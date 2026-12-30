extends Button

@export_file("*.tscn") var leads_to: String


func _pressed() -> void:
	SceneRouter.go_to(leads_to)
