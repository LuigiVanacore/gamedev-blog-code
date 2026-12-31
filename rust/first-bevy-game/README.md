# Your First Bevy Game, for Rust Developers

Code for the article [Your First Bevy Game, for Rust Developers](https://luigivanacore.com/rust/first-bevy-game/).

A ship that turns, accelerates and shoots among drifting rocks. Arrows or A, W, D to fly, space to
shoot. Tested with Bevy 0.20.1 and Rust 1.99.1.

```sh
cargo run --features dev                                 # fast builds after the first one
cargo test --features dev -- --nocapture every_monitor   # the ship at 30, 60, 144 and 240 fps
cargo build --release                                    # to share it, with the folder assets next to it
```

The first build compiles the whole engine and takes several minutes. There is no `Cargo.lock` here:
Cargo picks the newest compatible version of every library and writes yours.

The images are by [Kenney](https://kenney.nl/), from Space Shooter Redux, CC0: see
`assets/LICENSE-kenney.txt`.
