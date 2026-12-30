//! Step 4: one list for each kind of data. This is the idea of an ECS, not a whole one.

use std::thread;

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Position(pub f32, pub f32);

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Velocity(pub f32, pub f32);

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Cooldown(pub f32);

/// The entity 7 is whatever stays at place 7 of each list. None: it does not have that part.
#[derive(Default)]
pub struct World {
    pub positions: Vec<Option<Position>>,
    pub velocities: Vec<Option<Velocity>>,
    pub cooldowns: Vec<Option<Cooldown>>,
}

impl World {
    pub fn spawn(
        &mut self,
        position: Option<Position>,
        velocity: Option<Velocity>,
        cooldown: Option<Cooldown>,
    ) -> usize {
        self.positions.push(position);
        self.velocities.push(velocity);
        self.cooldowns.push(cooldown);
        self.positions.len() - 1
    }
}

/// Everything that has a position and a velocity moves.
pub fn move_all(positions: &mut [Option<Position>], velocities: &[Option<Velocity>], dt: f32) {
    for (position, velocity) in positions.iter_mut().zip(velocities) {
        if let (Some(position), Some(velocity)) = (position, velocity) {
            position.0 += velocity.0 * dt;
            position.1 += velocity.1 * dt;
        }
    }
}

/// Everything that has a cooldown gets closer to its next shot.
pub fn cool_down(cooldowns: &mut [Option<Cooldown>], dt: f32) {
    for cooldown in cooldowns.iter_mut().flatten() {
        cooldown.0 = (cooldown.0 - dt).max(0.0);
    }
}

/// The two systems write different lists, so they can run at the same time.
pub fn update(world: &mut World, dt: f32) {
    let World {
        positions,
        velocities,
        cooldowns,
    } = world;
    thread::scope(|scope| {
        scope.spawn(|| move_all(positions, velocities, dt));
        scope.spawn(|| cool_down(cooldowns, dt));
    });
}
