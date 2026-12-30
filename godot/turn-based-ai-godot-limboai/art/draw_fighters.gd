extends SceneTree
## Draws the two fighters and saves them next to this script.
##   godot --headless --path . --script res://art/draw_fighters.gd

const COLORS: Dictionary[String, Color] = {
	"k": Color("2b2436"), "r": Color("e8643c"), "y": Color("f8b84a"), "w": Color("f4f1e4"),
	"b": Color("5b8fd0"), "l": Color("b9d7f0"), "p": Color("e2788a"),
}

const SLIME: Array[String] = [
	"................",
	".......k........",
	"......kyk.......",
	".....kyyk.......",
	".....kyrkk......",
	"....kkrrrrkk....",
	"...krrrrrrrrk...",
	"..krryrrrrrrrk..",
	"..kryyrrrrrrrk..",
	".krrkwrrrkwrrrk.",
	".krrkkrrrkkrrrk.",
	".krrrrrrrrrrrrk.",
	".krrrrrkkrrrrrk.",
	".kyrrrrrrrrrryk.",
	"..kyyyyyyyyyyk..",
	"...kkkkkkkkkk...",
]
const OTTER: Array[String] = [
	"................",
	"....kk....kk....",
	"...kbbkkkkbbk...",
	"...kbbbbbbbbk...",
	"...kbkwbbkwbk...",
	"...kbkkbbkkbk...",
	"...kbllkkllbk...",
	"....kllppllk....",
	"...kbkllllkbk...",
	"..kbbbllllbbbk..",
	"..kbbbllllbbbkk.",
	"..kkbbllllbbkkbk",
	"...kbbllllbbkbbk",
	"...kbbllllbbkbk.",
	"...kbbkkkkbbkk..",
	"....kk....kk....",
]


func _init() -> void:
	_draw("slime", SLIME)
	_draw("otter", OTTER)
	quit()


func _draw(file: String, rows: Array[String]) -> void:
	var image := Image.create_empty(16, 16, false, Image.FORMAT_RGBA8)
	for y in 16:
		for x in 16:
			image.set_pixel(x, y, COLORS.get(rows[y][x], Color.TRANSPARENT))
	image.save_png("res://art/%s.png" % file)
