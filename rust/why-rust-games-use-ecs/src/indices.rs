//! Step 2: the target is a number, and nobody keeps a reference.

#[derive(Debug, Clone, PartialEq)]
pub struct Enemy {
    pub name: &'static str,
    pub position: f32,
    pub health: i32,
}

pub struct Missile {
    pub position: f32,
    pub target: usize,
}

/// Each enemy walks towards the weakest one and heals it.
pub fn heal_weakest(enemies: &mut [Enemy]) {
    for me in 0..enemies.len() {
        // Read first. The copies end the borrow.
        let weakest = (0..enemies.len())
            .min_by_key(|&i| enemies[i].health)
            .unwrap();
        let goal = enemies[weakest].position;
        // Then write, one enemy at a time.
        enemies[me].position += (goal - enemies[me].position).clamp(-1.0, 1.0);
        enemies[weakest].health += 1;
    }
}

/// Moves the missile and says who it is chasing.
pub fn chase(missile: &mut Missile, enemies: &[Enemy]) -> &'static str {
    let target = &enemies[missile.target];
    missile.position += (target.position - missile.position).clamp(-1.0, 1.0);
    target.name
}

/// Two enemies at once: the standard library checks that they are two.
pub fn duel(enemies: &mut [Enemy], a: usize, b: usize) {
    let Ok([a, b]) = enemies.get_disjoint_mut([a, b]) else {
        return; // the same enemy twice, or a place that does not exist
    };
    a.health -= b.health / 2;
    b.health -= a.health / 2;
}
