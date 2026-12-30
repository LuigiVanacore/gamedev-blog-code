class_name Enemy
extends RefCounted
## Something to read, write and call in the benchmark.

var health := 1_000_000_000


func hit(amount: int) -> void:
	health -= amount
