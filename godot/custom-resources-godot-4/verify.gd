extends Node
## Checks every claim of the article.
##   godot --headless --path . --import
##   godot --headless --path .


var failures := 0


func _ready() -> void:
	print("Godot %s, custom resource checks" % Engine.get_version_info().string)
	_check_monster()
	_check_catalog()
	print("%d failed" % failures)
	get_tree().quit(1 if failures > 0 else 0)


func _check_monster() -> void:
	print("Shared species, one Monster each")
	var fernkit := load("res://data/species/fernkit.tres") as MonsterSpecies
	var first := Monster.new(fernkit, 5)
	var second := Monster.new(fernkit, 5)
	first.take_damage(7)
	first.moves[0].uses_left -= 1
	print("  first %d/%d, second %d/%d" % [first.current_hp, first.max_hp(), second.current_hp, second.max_hp()])
	_expect(second.current_hp == second.max_hp(), "hurting one leaves the other alone")
	_expect(second.moves[0].uses_left == 20, "and so do the uses of a move")
	_expect(first.species == second.species, "the species is one object")
	_expect(fernkit.duplicate() != fernkit, "a duplicated species is not equal to the original")


func _check_catalog() -> void:
	print("Catalog")
	var catalog := load("res://data/catalog.tres") as Catalog
	_expect(catalog.find_species(&"fernkit") == load("res://data/species/fernkit.tres"), "an id finds the species")
	print("  DirAccess:      %s" % ", ".join(DirAccess.get_files_at("res://data/species")))
	print("  ResourceLoader: %s" % ", ".join(ResourceLoader.list_directory("res://data/species")))


func _expect(condition: bool, label: String) -> void:
	print("  %s  %s" % ["PASS" if condition else "FAIL", label])
	if not condition:
		failures += 1
