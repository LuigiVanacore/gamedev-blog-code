extends Node
## Signals between systems that do not know each other. Keep this list short:
## inside one scene, connect nodes directly.

@warning_ignore_start("unused_signal")

## A short message for the player, such as "Your bag is full".
signal notice_requested(text: String)

## The player entered another map.
signal map_changed(map_id: StringName)

## The player wants to go to bed.
signal sleep_requested

## Someone opens a window that stops the game: a chest, the shop.
signal screen_requested(screen: GameScreen)

## The player wants to talk to a villager.
signal talk_requested(villager: Villager)

@warning_ignore_restore("unused_signal")
