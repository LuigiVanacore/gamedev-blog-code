class_name Boss
extends Node
## The state machine says which phase it is. The tree of the phase says what to do.

const MAX_HEALTH := 100

var health := MAX_HEALTH

@onready var hsm: LimboHSM = $LimboHSM
@onready var phase_one: BTState = $LimboHSM/PhaseOne
@onready var phase_two: BTState = $LimboHSM/PhaseTwo
@onready var defeated: LimboState = $LimboHSM/Defeated


func _ready() -> void:
	hsm.add_transition(phase_one, phase_two, phase_one.success_event)
	hsm.add_transition(phase_two, defeated, phase_two.success_event)
	hsm.initialize(self)
	# Both trees read the target from here.
	hsm.blackboard.set_var(&"target", "Ada")
	hsm.set_active(true)
