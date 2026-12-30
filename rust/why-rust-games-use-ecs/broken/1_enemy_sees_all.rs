// Does not compile, on purpose: error E0499.
struct Enemy {
    position: f32,
    health: i32,
}

impl Enemy {
    /// Walks towards the weakest enemy of the group and heals it.
    fn update(&mut self, everyone: &mut Vec<Enemy>) {
        let weakest = everyone.iter_mut().min_by_key(|e| e.health).unwrap();
        self.position += (weakest.position - self.position).clamp(-1.0, 1.0);
        weakest.health += 1;
    }
}

fn main() {
    let mut enemies = vec![
        Enemy { position: 0.0, health: 10 },
        Enemy { position: 8.0, health: 3 },
    ];
    for enemy in &mut enemies {
        enemy.update(&mut enemies);
    }
}
