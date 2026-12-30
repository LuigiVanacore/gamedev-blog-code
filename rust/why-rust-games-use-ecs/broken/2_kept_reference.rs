// Does not compile, on purpose: error E0502.
struct Enemy {
    position: f32,
}

struct Missile<'a> {
    target: &'a Enemy,
}

fn main() {
    let mut enemies = vec![Enemy { position: 0.0 }, Enemy { position: 8.0 }];
    let missile = Missile { target: &enemies[1] };
    for enemy in &mut enemies {
        enemy.position += 1.0;
    }
    println!("the missile flies to {}", missile.target.position);
}
