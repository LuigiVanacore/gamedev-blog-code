extends Node
## Checks every claim of the article.
##   godot --headless --path . --import
##   godot --headless --path .

const STATS_PATH := "res://checks/bad_stats.tres"

var failures := 0


func _ready() -> void:
	print("Godot %s, custom resource checks" % Engine.get_version_info().string)
	_check_shared()
	_check_cache()
	_check_constant()
	_check_copies()
	_check_local_to_scene()
	_check_monster()
	_check_catalog()
	print("%d failed" % failures)
	get_tree().quit(1 if failures > 0 else 0)


func _check_shared() -> void:
	print("Two instances of the same scene")
	var scene := load("res://checks/bad_monster.tscn") as PackedScene
	var first := scene.instantiate() as BadMonster
	var second := scene.instantiate() as BadMonster
	first.take_damage(10)
	print("  first %d, second %d" % [first.stats.current_hp, second.stats.current_hp])
	_expect(second.stats.current_hp == 35, "hurting one hurts both")
	_expect(first.stats == second.stats, "because they hold the same object")
	first.free()
	second.free()


func _check_cache() -> void:
	print("The cache")
	const PATH := "res://checks/cached_stats.tres"
	var stats := load(PATH) as BadStats
	stats.current_hp = 1
	_expect((load(PATH) as BadStats).current_hp == 1, "load() returns the changed object while it is in use")
	stats = null
	_expect((load(PATH) as BadStats).current_hp == 45, "and a new one from the file when nobody holds it")


func _check_constant() -> void:
	print("const and preload")
	const STATS := preload(STATS_PATH)
	# STATS.current_hp = 20 does not compile: "Cannot assign a new value to a constant."
	var stats := STATS
	stats.current_hp = 20
	_expect((load(STATS_PATH) as BadStats).current_hp == 20, "a variable is enough to change a constant resource")
	_expect(STATS.current_hp == 45, "but the constant still reads the value it had when the script was compiled")
	stats.current_hp = 45


func _check_copies() -> void:
	print("What a copy shares with the original")
	var original := load(STATS_PATH) as BadStats
	original.poisoned = true
	var copies: Dictionary[String, BadStats] = {
		"duplicate()": original.duplicate(),
		"duplicate(true)": original.duplicate(true),
		"duplicate_deep(ALL)": original.duplicate_deep(Resource.DEEP_DUPLICATE_ALL),
	}
	for label in copies:
		var copy := copies[label]
		print("  %-20s number %s, array %s, dictionary %s, sub-resource %s, file %s, plain variable %s" % [
				label,
				_shared(copy, original, func(s: BadStats) -> void: s.current_hp += 1,
						func(s: BadStats) -> int: return s.current_hp),
				_shared(copy, original, func(s: BadStats) -> void: s.statuses.append(&"x"),
						func(s: BadStats) -> int: return s.statuses.size()),
				_shared(copy, original, func(s: BadStats) -> void: s.resistances[StringName(label)] = 1.0,
						func(s: BadStats) -> int: return s.resistances.size()),
				"shared" if copy.bonus == original.bonus else "copied",
				"shared" if copy.move == original.move else "copied",
				"copied" if copy.poisoned else "lost"])
		if copy.bonus != original.bonus:
			print("    the move inside the sub-resource: %s" %
					("shared" if copy.bonus.move == original.bonus.move else "copied"))
		_expect(copy.resource_path == "", "the copy has no path")
	original.poisoned = false
	var strict := load("res://checks/needs_level.tres") as NeedsLevel
	_expect(strict == null, "a resource whose _init() needs an argument cannot be loaded (error above expected)")
	var strict_copy := NeedsLevel.new(5).duplicate() as NeedsLevel
	_expect(strict_copy == null, "or duplicated (error above expected)")


func _shared(copy: BadStats, original: BadStats, change: Callable, read: Callable) -> String:
	var before: int = read.call(original)
	change.call(copy)
	return "copied" if read.call(original) == before else "shared"


func _check_local_to_scene() -> void:
	print("Local to scene")
	for path: String in ["res://checks/local_monster.tscn", "res://checks/local_file_monster.tscn"]:
		_check_local_scene(load(path))


func _check_local_scene(scene: PackedScene) -> void:
	var first := scene.instantiate() as BadMonster
	var second := scene.instantiate() as BadMonster
	first.take_damage(10)
	print("  first %d, second %d" % [first.stats.current_hp, second.stats.current_hp])
	_expect(second.stats.current_hp == 45, "each instance has its own copy")
	first.free()
	second.free()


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
