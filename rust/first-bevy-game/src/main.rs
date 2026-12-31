//! A ship that turns, accelerates and shoots among drifting rocks.
//! Arrows or A, W, D to fly, space to shoot.

use bevy::prelude::*;
use bevy::window::PrimaryWindow;

const TURN_SPEED: f32 = 4.0; // radians per second
const THRUST: f32 = 450.0; // pixels per second, every second
const MAX_SPEED: f32 = 420.0; // pixels per second
const DRAG: f32 = 0.8; // how quickly the ship slows down without the engine
const SHOT_SPEED: f32 = 700.0; // pixels per second
const SHOT_SECONDS: f32 = 1.0; // how long a shot lives
const NOSE: f32 = 28.0; // from the center of the ship to its tip
const EDGE: f32 = 40.0; // how far outside the window things go before they come back

/// Marks the ship of the player.
#[derive(Component)]
struct Player;

/// Pixels per second.
#[derive(Component, Default)]
struct Velocity(Vec2);

/// Radians per second.
#[derive(Component)]
struct Spin(f32);

/// Leaves from one side of the window and comes back from the other.
#[derive(Component)]
struct Wrap;

/// Removes the entity when the time is over.
#[derive(Component)]
struct Lifetime(Timer);

fn main() {
    App::new()
        .add_plugins(DefaultPlugins.set(WindowPlugin {
            primary_window: Some(Window {
                title: "My first Bevy game".into(),
                resolution: (1280, 720).into(),
                ..default()
            }),
            ..default()
        }))
        .insert_resource(ClearColor(Color::srgb_u8(0x14, 0x12, 0x1f)))
        .add_plugins(game)
        .run();
}

/// Everything that is the game and not the window: the tests use it too.
fn game(app: &mut App) {
    app.add_systems(Startup, (spawn_camera, spawn_ship, spawn_rocks))
        .add_systems(
            Update,
            (
                turn_ship, push_ship, shoot, move_all, spin_all, wrap_all, expire,
            )
                .chain(),
        );
}

fn spawn_camera(mut commands: Commands) {
    commands.spawn(Camera2d);
}

fn spawn_ship(mut commands: Commands, assets: Res<AssetServer>) {
    commands.spawn((
        Player,
        Sprite::from_image(assets.load("ship.png")),
        Transform::from_xyz(0.0, 0.0, 2.0).with_scale(Vec3::splat(0.6)),
        Velocity::default(),
        Wrap,
    ));
}

fn spawn_rocks(mut commands: Commands, assets: Res<AssetServer>) {
    // Where it starts, where it goes, how fast it spins
    let rocks = [
        (vec2(-420.0, 210.0), vec2(60.0, -25.0), 0.5),
        (vec2(380.0, 240.0), vec2(-45.0, -50.0), -0.8),
        (vec2(450.0, -180.0), vec2(-70.0, 30.0), 0.3),
        (vec2(-300.0, -240.0), vec2(35.0, 55.0), -0.4),
    ];
    for (position, velocity, spin) in rocks {
        commands.spawn((
            Sprite::from_image(assets.load("rock.png")),
            Transform::from_translation(position.extend(0.0)),
            Velocity(velocity),
            Spin(spin),
            Wrap,
        ));
    }
}

fn turn_ship(
    keys: Res<ButtonInput<KeyCode>>,
    time: Res<Time>,
    mut ship: Single<&mut Transform, With<Player>>,
) {
    let mut direction = 0.0;
    if keys.any_pressed([KeyCode::ArrowLeft, KeyCode::KeyA]) {
        direction += 1.0;
    }
    if keys.any_pressed([KeyCode::ArrowRight, KeyCode::KeyD]) {
        direction -= 1.0;
    }
    ship.rotate_z(direction * TURN_SPEED * time.delta_secs());
}

fn push_ship(
    keys: Res<ButtonInput<KeyCode>>,
    time: Res<Time>,
    ship: Single<(&Transform, &mut Velocity), With<Player>>,
) {
    let (transform, mut velocity) = ship.into_inner();
    let dt = time.delta_secs();
    if keys.any_pressed([KeyCode::ArrowUp, KeyCode::KeyW]) {
        // The ship in the image points up, so "forward" is its own up.
        let forward = transform.up().truncate();
        velocity.0 = (velocity.0 + forward * THRUST * dt).clamp_length_max(MAX_SPEED);
    }
    velocity.0 *= (-DRAG * dt).exp();
}

fn shoot(
    mut commands: Commands,
    keys: Res<ButtonInput<KeyCode>>,
    assets: Res<AssetServer>,
    ship: Single<(&Transform, &Velocity), With<Player>>,
) {
    if !keys.just_pressed(KeyCode::Space) {
        return;
    }
    let (transform, velocity) = ship.into_inner();
    let forward = transform.up().truncate();
    let nose = transform.translation.truncate() + forward * NOSE;
    commands.spawn((
        Sprite::from_image(assets.load("laser.png")),
        Transform {
            translation: nose.extend(1.0),
            rotation: transform.rotation,
            scale: Vec3::splat(0.6),
        },
        Velocity(velocity.0 + forward * SHOT_SPEED),
        Wrap,
        Lifetime(Timer::from_seconds(SHOT_SECONDS, TimerMode::Once)),
    ));
}

fn move_all(time: Res<Time>, mut things: Query<(&Velocity, &mut Transform)>) {
    for (velocity, mut transform) in &mut things {
        transform.translation += velocity.0.extend(0.0) * time.delta_secs();
    }
}

fn spin_all(time: Res<Time>, mut things: Query<(&Spin, &mut Transform)>) {
    for (spin, mut transform) in &mut things {
        transform.rotate_z(spin.0 * time.delta_secs());
    }
}

fn wrap_all(
    window: Single<&Window, With<PrimaryWindow>>,
    mut things: Query<&mut Transform, With<Wrap>>,
) {
    let half = window.size() / 2.0 + EDGE;
    for mut transform in &mut things {
        let at = &mut transform.translation;
        if at.x.abs() > half.x {
            at.x = -half.x * at.x.signum();
        }
        if at.y.abs() > half.y {
            at.y = -half.y * at.y.signum();
        }
    }
}

fn expire(mut commands: Commands, time: Res<Time>, mut things: Query<(Entity, &mut Lifetime)>) {
    for (entity, mut lifetime) in &mut things {
        if lifetime.0.tick(time.delta()).is_finished() {
            commands.entity(entity).despawn();
        }
    }
}

#[cfg(test)]
mod tests;
