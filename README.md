# Code from the blog

The code behind the articles on [luigivanacore.com](https://luigivanacore.com/): one folder for
each article, with the same path as its address. Every folder works on its own and has a README
with the commands to run it.

## Go

| Folder | Article | What is inside |
| --- | --- | --- |
| [`why-go-for-game-development`](go/why-go-for-game-development/) | [Is Go Good for Game Development? Where It Fits](https://luigivanacore.com/go/why-go-for-game-development/) | what garbage in every frame costs, and a level that loads in the background |
| [`first-game-loop-ebitengine`](go/first-game-loop-ebitengine/) | [Your First Game Loop in Ebitengine](https://luigivanacore.com/go/first-game-loop-ebitengine/) | a window, a player, a fixed timestep and debug text |
| [`sprites-animation-ebitengine`](go/sprites-animation-ebitengine/) | [Sprites and Frame Animation in Ebitengine](https://luigivanacore.com/go/sprites-animation-ebitengine/) | cut a sheet, animate it, four directions and an attack |
| [`infinite-tilemap-camera-ebitengine`](go/infinite-tilemap-camera-ebitengine/) | [Infinite Tilemaps and a Camera in Ebitengine](https://luigivanacore.com/go/infinite-tilemap-camera-ebitengine/) | a map without borders, a camera, digging and zoom |
| [`collision-detection-ebitengine`](go/collision-detection-ebitengine/) | [Collision Detection in Ebitengine, Without a Library](https://luigivanacore.com/go/collision-detection-ebitengine/) | circles, layers, walls and shots that go through |
| [`ecs-in-go-dense-arrays-vs-interfaces`](go/ecs-in-go-dense-arrays-vs-interfaces/) | [ECS in Go: Dense Arrays vs Interfaces, Benchmarked](https://luigivanacore.com/go/ecs-in-go-dense-arrays-vs-interfaces/) | four ways to store components, and a small world |
| [`go-garbage-collector-frame-budget`](go/go-garbage-collector-frame-budget/) | [The Go Garbage Collector and Your Frame Budget](https://luigivanacore.com/go/go-garbage-collector-frame-budget/) | `GOGC`, `GOMEMLIMIT`, pointers in the live heap, a garbage meter |
| [`go-game-webassembly`](go/go-game-webassembly/) | [Ship a Go Game to the Browser with WebAssembly](https://luigivanacore.com/go/go-game-webassembly/) | a small arena for the browser, with sound, touch and a saved score |

## Godot 4

| Folder | Article | What is inside |
| --- | --- | --- |
| [`does-static-typing-make-gdscript-faster`](godot/does-static-typing-make-gdscript-faster/) | [Does Static Typing Make GDScript Faster? I Measured It](https://luigivanacore.com/godot/does-static-typing-make-gdscript-faster/) | thirty GDScript cases with and without types, and a tower with four mistakes |
| [`signals-vs-direct-calls-godot-4`](godot/signals-vs-direct-calls-godot-4/) | [Signals vs Direct Calls in Godot 4: A Decision Rule](https://luigivanacore.com/godot/signals-vs-direct-calls-godot-4/) | what happens with double connections and wrong types |
| [`state-machines-godot-4`](godot/state-machines-godot-4/) | [State Machines in Godot 4 Without a Plugin](https://luigivanacore.com/godot/state-machines-godot-4/) | a node-based state machine with a test |
| [`autoloads-event-bus-godot-4`](godot/autoloads-event-bus-godot-4/) | [Godot 4 Autoloads: What Deserves to Be Global?](https://luigivanacore.com/godot/autoloads-event-bus-godot-4/) | a small farm with an event bus, a clock, a fade and a new game |
| [`custom-resources-godot-4`](godot/custom-resources-godot-4/) | [Custom Resources in Godot 4 Without Shared-State Bugs](https://luigivanacore.com/godot/custom-resources-godot-4/) | shared species, one object per monster, a room to play in, copies |
| [`limboai-first-behavior-tree`](godot/limboai-first-behavior-tree/) | [LimboAI in Godot 4: Your First Behavior Tree](https://luigivanacore.com/godot/limboai-first-behavior-tree/) | a villager that wanders |
| [`limboai-state-machine-or-behavior-tree`](godot/limboai-state-machine-or-behavior-tree/) | [LimboAI: State Machine or Behavior Tree?](https://luigivanacore.com/godot/limboai-state-machine-or-behavior-tree/) | the same guard with three trees and one state machine |
| [`turn-based-ai-godot-limboai`](godot/turn-based-ai-godot-limboai/) | [Turn-Based Enemy AI in Godot with LimboAI](https://luigivanacore.com/godot/turn-based-ai-godot-limboai/) | a battle to play, four enemies, 2,000 simulated fights |
| [`unit-testing-godot-4-gut`](godot/unit-testing-godot-4-gut/) | [Unit Testing a Godot 4 Game with GUT](https://luigivanacore.com/godot/unit-testing-godot-4-gut/) | a battle, its 14 tests and the workflow that runs them |

## Rust

| Folder | Article | What is inside |
| --- | --- | --- |
| [`why-rust-games-use-ecs`](rust/why-rust-games-use-ecs/) | [Why Rust Games Use an ECS: A Borrow Checker Story](https://luigivanacore.com/rust/why-rust-games-use-ecs/) | from a compiler error to a small ECS, in four steps |
| [`first-bevy-game`](rust/first-bevy-game/) | [Your First Bevy Game, for Rust Developers](https://luigivanacore.com/rust/first-bevy-game/) | a ship, rocks and shots in Bevy, with tests that play without a window |

## Java

| Folder | Article | What is inside |
| --- | --- | --- |
| [`first-game-loop-libgdx`](java/first-game-loop-libgdx/) | Your First Game Loop in LibGDX (not online yet) | a window, a player and a clamped delta |
| [`gc-tuning-60fps-java-game-loop`](java/gc-tuning-60fps-java-game-loop/) | GC Tuning for a 60 FPS Java Game Loop (not online yet) | frame times with G1, ZGC, Parallel and Serial |

## Tested with

The folders say which version each example was written for. In December 2026 the checks give the
same results on Godot 4.8 with LimboAI 1.9.0, and the tests of the Ebitengine examples pass with
Ebitengine 2.10.7. LimboAI 1.9.0 needs Godot 4.8: on Godot 4.7 stay with 1.8.1.

## License

[MIT](LICENSE): use the code in your own games, free or commercial. Keep the copyright notice
with it. LimboAI, GUT, Ebitengine, Bevy and LibGDX are not included here and have their own licenses.
