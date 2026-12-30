# Why Rust Games Use an ECS: A Borrow Checker Story

Code for the article [Why Rust Games Use an ECS: A Borrow Checker Story](https://luigivanacore.com/rust/why-rust-games-use-ecs/).

The same small battle stored in four ways, from a `Vec<Enemy>` that does not compile to one list
for each component. No dependencies. Tested with Rust 1.99.1.

```sh
cargo run                               # the four steps, one after the other
cargo test                              # also checks that the files in broken/ do not compile
cargo run --release --example layouts   # how long it takes to move everybody
```

- `broken`: three programs that the compiler must refuse, each with its error.
- `src/shared.rs`: `Rc<RefCell<...>>`, and the panic.
- `src/indices.rs`: numbers instead of references, and the target that changes by itself.
- `src/arena.rs`: an index with a generation.
- `src/components.rs`: one list for each kind of data, and two systems on two threads.

`cargo run` prints a panic in the first step: it is part of the example.
