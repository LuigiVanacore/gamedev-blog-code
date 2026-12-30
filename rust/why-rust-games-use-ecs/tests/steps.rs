use std::panic::{AssertUnwindSafe, catch_unwind};

use why_rust_games_use_ecs::arena::Arena;
use why_rust_games_use_ecs::components::{Cooldown, Position, Velocity, World, update};
use why_rust_games_use_ecs::indices::{Enemy, Missile, chase, duel, heal_weakest};
use why_rust_games_use_ecs::shared;

fn enemy(name: &'static str, position: f32, health: i32) -> Enemy {
    Enemy {
        name,
        position,
        health,
    }
}

#[test]
fn refcell_heals_another_enemy() {
    let group = shared::group(&[10, 3]);
    shared::update(&group[0], &group);
    assert_eq!(group[1].borrow().health, 4);
    assert_eq!(group[0].borrow().position, 1.0);
}

#[test]
fn refcell_panics_when_the_weakest_heals_itself() {
    let group = shared::group(&[10, 3]);
    assert!(catch_unwind(AssertUnwindSafe(|| shared::update(&group[1], &group))).is_err());
}

#[test]
fn indices_let_the_weakest_heal_itself() {
    let mut enemies = vec![enemy("a", 0.0, 10), enemy("b", 8.0, 3)];
    heal_weakest(&mut enemies);
    assert_eq!(enemies[0], enemy("a", 1.0, 10));
    assert_eq!(enemies[1], enemy("b", 8.0, 5)); // healed by both
}

#[test]
fn a_plain_index_changes_target_after_a_removal() {
    let mut enemies = vec![
        enemy("slime", 0.0, 1),
        enemy("bat", 5.0, 1),
        enemy("dragon", 9.0, 1),
    ];
    let mut missile = Missile {
        position: 0.0,
        target: 1,
    };
    assert_eq!(chase(&mut missile, &enemies), "bat");
    enemies.swap_remove(1);
    assert_eq!(chase(&mut missile, &enemies), "dragon");
}

#[test]
fn an_old_id_finds_nothing() {
    let mut arena = Arena::default();
    let bat = arena.insert("bat");
    assert_eq!(arena.remove(bat), Some("bat"));
    assert_eq!(arena.remove(bat), None);
    let dragon = arena.insert("dragon");
    assert_eq!(arena.get(bat), None);
    assert_eq!(arena.get_mut(bat), None);
    assert_eq!(arena.get(dragon), Some(&"dragon"));
    assert_eq!(arena.iter_mut().count(), 1);
}

#[test]
fn systems_touch_only_who_has_the_components() {
    let mut world = World::default();
    let bat = world.spawn(Some(Position(0.0, 0.0)), Some(Velocity(60.0, 0.0)), None);
    let tower = world.spawn(Some(Position(5.0, 5.0)), None, Some(Cooldown(1.0)));
    update(&mut world, 0.5);
    assert_eq!(world.positions[bat], Some(Position(30.0, 0.0)));
    assert_eq!(world.positions[tower], Some(Position(5.0, 5.0)));
    assert_eq!(world.cooldowns[tower], Some(Cooldown(0.5)));
}

#[test]
fn a_duel_needs_two_enemies() {
    let mut enemies = vec![enemy("a", 0.0, 10), enemy("b", 8.0, 6)];
    duel(&mut enemies, 0, 1);
    assert_eq!((enemies[0].health, enemies[1].health), (7, 3));
    duel(&mut enemies, 1, 1);
    assert_eq!((enemies[0].health, enemies[1].health), (7, 3));
}
