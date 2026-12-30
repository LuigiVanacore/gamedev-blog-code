//! Shows the four steps one after the other: cargo run

use std::panic;

use why_rust_games_use_ecs::arena::Arena;
use why_rust_games_use_ecs::components::{Cooldown, Position, Velocity, World, update};
use why_rust_games_use_ecs::indices::{Enemy, Missile, chase, heal_weakest};
use why_rust_games_use_ecs::shared;

fn enemy(name: &'static str, position: f32) -> Enemy {
    Enemy {
        name,
        position,
        health: 10,
    }
}

fn main() {
    println!("1. Rc<RefCell<...>>");
    let group = shared::group(&[10, 3, 7]);
    shared::update(&group[0], &group);
    println!(
        "   enemy 0 healed enemy 1: {} health",
        group[1].borrow().health
    );
    let result = panic::catch_unwind(panic::AssertUnwindSafe(|| {
        shared::update(&group[1], &group)
    }));
    println!(
        "   enemy 1, the weakest, healed itself: {}",
        if result.is_err() { "panic" } else { "ok" }
    );

    println!("2. Indices");
    let mut enemies = vec![enemy("slime", 0.0), enemy("bat", 5.0), enemy("dragon", 9.0)];
    heal_weakest(&mut enemies);
    let mut missile = Missile {
        position: 0.0,
        target: 1,
    };
    println!(
        "   the missile chases the {}",
        chase(&mut missile, &enemies)
    );
    enemies.swap_remove(1); // the bat dies, the last one takes its place
    println!(
        "   the bat dies: now it chases the {}",
        chase(&mut missile, &enemies)
    );

    println!("3. Generations");
    let mut arena = Arena::default();
    arena.insert(enemy("slime", 0.0));
    let bat = arena.insert(enemy("bat", 5.0));
    arena.remove(bat);
    let dragon = arena.insert(enemy("dragon", 9.0));
    println!("   old id {bat:?}: {:?}", arena.get(bat).map(|e| e.name));
    println!(
        "   new id {dragon:?}: {:?}",
        arena.get(dragon).map(|e| e.name)
    );

    println!("4. Components");
    let mut world = World::default();
    let bat = world.spawn(Some(Position(0.0, 0.0)), Some(Velocity(60.0, 0.0)), None);
    let tower = world.spawn(Some(Position(5.0, 5.0)), None, Some(Cooldown(1.0)));
    update(&mut world, 0.5);
    println!(
        "   bat: {:?}, tower: {:?}",
        world.positions[bat], world.positions[tower]
    );
    println!("   cooldown of the tower: {:?}", world.cooldowns[tower]);
}
