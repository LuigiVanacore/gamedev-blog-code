extends Node
## Signals between systems that do not know each other. Keep this list short:
## inside one scene, connect nodes directly.

@warning_ignore_start("unused_signal")

## A short message for the player, such as "Your bag is full".
signal notice_requested(text: String)

## The player wants to go to bed.
signal sleep_requested

@warning_ignore_restore("unused_signal")
