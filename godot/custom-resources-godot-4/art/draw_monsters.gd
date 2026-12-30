extends SceneTree
## Draws the two monsters and saves them next to this script.
##   godot --headless --path . --script res://art/draw_monsters.gd

const COLORS: Dictionary[String, Color] = {
	"k": Color("2b2436"), "g": Color("6fbf5f"), "d": Color("3f8a4b"), "w": Color("f4f1e4"),
	"b": Color("6aa9e0"), "n": Color("3f6fae"), "o": Color("f0a13c"), "r": Color("e2788a"),
}

const FERNKIT: Array[String] = [
	"................",
	"..kk......kk....",
	".kggk....kggk...",
	".kgrgk..kgrgk...",
	".kggggkkggggk...",
	".kggggggggggk.kk",
	".kgkwggggkwgkkdk",
	".kgkkggggkkgkdgk",
	".kggggkkggggkgdk",
	"..kgwwwwwwgkkdgk",
	"...kkwwwwkkkdgk.",
	"...kggwwggggdk..",
	"...kggwwgggkk...",
	"...kgkggkggk....",
	"...kwkkkkwwk....",
	"....k....kk.....",
]
const PIPWING: Array[String] = [
	"................",
	"......kk........",
	".....kbbkk......",
	"....kbbbbbk.....",
	"...kbbbbbbbk....",
	"...kbkwbbkwk....",
	"...kbkkbbkkk....",
	"..kkbbbookbk....",
	".knkbbbbobbkkk..",
	".knnkbwwwbknnk..",
	".knnnkwwwknnnk..",
	"..knnkwwwknnk...",
	"...kkbwwwbkk....",
	"....kkbbbkk.....",
	".....kokok......",
	".....k.k.k......",
]


func _init() -> void:
	_draw("fernkit", FERNKIT)
	_draw("pipwing", PIPWING)
	quit()


func _draw(file: String, rows: Array[String]) -> void:
	var image := Image.create_empty(16, 16, false, Image.FORMAT_RGBA8)
	for y in 16:
		for x in 16:
			image.set_pixel(x, y, COLORS.get(rows[y][x], Color.TRANSPARENT))
	image.save_png("res://art/%s.png" % file)
