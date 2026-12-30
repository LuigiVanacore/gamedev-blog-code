//! How long does it take to move everybody? The same work on the designs of the article.
//! cargo run --release --example layouts

use std::cell::RefCell;
use std::hint::black_box;
use std::rc::Rc;
use std::time::{Duration, Instant};

use why_rust_games_use_ecs::arena::Arena;
use why_rust_games_use_ecs::components::{Position, Velocity, World, move_all};

const DT: f32 = 1.0 / 60.0;
const ROUNDS: usize = 300;

/// What an enemy usually carries. Moving it needs only the first two.
#[derive(Clone)]
struct Enemy {
    position: Position,
    velocity: Velocity,
    _health: [i32; 2],
    _name: String,
    _inventory: [u32; 12],
}

fn enemy(i: usize) -> Enemy {
    Enemy {
        position: Position(i as f32, 0.0),
        velocity: Velocity(1.0, -1.0),
        _health: [10, 10],
        _name: String::new(),
        _inventory: [0; 12],
    }
}

fn step(enemy: &mut Enemy) {
    enemy.position.0 += enemy.velocity.0 * DT;
    enemy.position.1 += enemy.velocity.1 * DT;
}

/// The middle value of many runs, in nanoseconds per entity.
fn measure(count: usize, mut work: impl FnMut()) -> f64 {
    let mut times: Vec<Duration> = (0..ROUNDS)
        .map(|_| {
            let start = Instant::now();
            work();
            start.elapsed()
        })
        .collect();
    times.sort();
    times[ROUNDS / 2].as_nanos() as f64 / count as f64
}

/// A small random number generator, always with the same sequence.
fn shuffle<T>(list: &mut [T]) {
    let mut state = 0x2545_f491_4f6c_dd1d_u64;
    for i in (1..list.len()).rev() {
        state ^= state << 13;
        state ^= state >> 7;
        state ^= state << 17;
        list.swap(i, (state % (i as u64 + 1)) as usize);
    }
}

fn main() {
    println!(
        "one enemy: {} bytes, {ROUNDS} rounds, nanoseconds per enemy",
        size_of::<Enemy>()
    );
    println!(
        "{:>9} {:>12} {:>12} {:>8} {:>12}",
        "enemies", "Rc in order", "Rc shuffled", "arena", "components"
    );
    for count in [1_000, 10_000, 100_000] {
        let mut shared: Vec<_> = (0..count)
            .map(|i| Rc::new(RefCell::new(enemy(i))))
            .collect();
        let in_order = measure(count, || {
            shared.iter().for_each(|e| step(&mut e.borrow_mut()))
        });
        shuffle(&mut shared);
        let shuffled = measure(count, || {
            shared.iter().for_each(|e| step(&mut e.borrow_mut()))
        });
        black_box(&shared);

        let mut arena = Arena::default();
        for i in 0..count {
            arena.insert(enemy(i));
        }
        let in_arena = measure(count, || arena.iter_mut().for_each(step));
        black_box(&arena);

        let mut world = World::default();
        for i in 0..count {
            let enemy = enemy(i);
            world.spawn(Some(enemy.position), Some(enemy.velocity), None);
        }
        let split = measure(count, || {
            move_all(&mut world.positions, &world.velocities, DT)
        });
        black_box(&world);

        println!("{count:>9} {in_order:>12.2} {shuffled:>12.2} {in_arena:>8.2} {split:>12.2}");
    }
}
