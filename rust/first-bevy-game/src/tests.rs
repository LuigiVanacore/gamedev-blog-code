//! The whole game without a window: time moves only when the test says so.

use std::time::Duration;

use bevy::time::TimeUpdateStrategy;
use bevy::window::PrimaryWindow;

use super::*;

/// The game at `fps` frames per second, after its first frame.
fn start(fps: f64) -> App {
    let mut app = App::new();
    app.add_plugins((MinimalPlugins, AssetPlugin::default()))
        .init_asset::<Image>()
        .init_resource::<ButtonInput<KeyCode>>()
        .insert_resource(TimeUpdateStrategy::ManualDuration(Duration::from_secs_f64(
            1.0 / fps,
        )))
        .add_plugins(game);
    app.world_mut().spawn((
        Window {
            resolution: (1280, 720).into(),
            ..default()
        },
        PrimaryWindow,
    ));
    app.update(); // runs Startup; the time of the first frame is zero
    app
}

fn hold(app: &mut App, key: KeyCode) {
    app.world_mut()
        .resource_mut::<ButtonInput<KeyCode>>()
        .press(key);
}

fn frames(app: &mut App, count: u32) {
    for _ in 0..count {
        app.update();
        // What Bevy does in a real game: "just pressed" lasts one frame
        app.world_mut()
            .resource_mut::<ButtonInput<KeyCode>>()
            .clear();
    }
}

/// Position, rotation and speed of the ship.
fn ship(app: &mut App) -> (Vec3, Quat, Vec2) {
    let mut query = app
        .world_mut()
        .query_filtered::<(&Transform, &Velocity), With<Player>>();
    let (transform, velocity) = query.single(app.world()).unwrap();
    (transform.translation, transform.rotation, velocity.0)
}

fn shots(app: &mut App) -> usize {
    app.world_mut()
        .query::<&Lifetime>()
        .iter(app.world())
        .count()
}

#[test]
fn the_ship_flies_where_it_points() {
    let mut app = start(60.0);
    hold(&mut app, KeyCode::ArrowUp);
    frames(&mut app, 30);
    let (position, _, velocity) = ship(&mut app);
    assert!(position.y > 20.0 && position.x == 0.0, "{position}");
    assert!(velocity.y > 100.0 && velocity.length() <= MAX_SPEED);
}

#[test]
fn left_turns_left() {
    let mut app = start(60.0);
    hold(&mut app, KeyCode::ArrowLeft);
    frames(&mut app, 15);
    let (_, rotation, _) = ship(&mut app);
    let angle = rotation.to_euler(EulerRot::XYZ).2;
    assert!((angle - TURN_SPEED * 0.25).abs() < 0.001, "{angle}");
}

#[test]
fn one_press_is_one_shot_and_it_lives_one_second() {
    let mut app = start(60.0);
    hold(&mut app, KeyCode::Space);
    frames(&mut app, 30);
    assert_eq!(shots(&mut app), 1);
    frames(&mut app, 40);
    assert_eq!(shots(&mut app), 0);
}

#[test]
fn the_ship_comes_back_from_the_other_side() {
    let mut app = start(60.0);
    let mut query = app
        .world_mut()
        .query_filtered::<&mut Transform, With<Player>>();
    query.single_mut(app.world_mut()).unwrap().translation.x = 690.0;
    frames(&mut app, 1);
    assert_eq!(ship(&mut app).0.x, -680.0);
}

#[test]
fn without_a_ship_the_game_goes_on() {
    let mut app = start(60.0);
    let mut query = app.world_mut().query_filtered::<Entity, With<Player>>();
    let player = query.single(app.world()).unwrap();
    app.world_mut().despawn(player);
    hold(&mut app, KeyCode::Space);
    frames(&mut app, 10);
    assert_eq!(shots(&mut app), 0);
}

/// How far the ship goes in one second of thrust, for each frame rate.
/// cargo test -- --nocapture every_monitor
#[test]
fn every_monitor_gets_the_same_ship() {
    let mut distances = Vec::new();
    for fps in [30.0, 60.0, 144.0, 240.0] {
        let mut app = start(fps);
        hold(&mut app, KeyCode::ArrowUp);
        frames(&mut app, fps as u32);
        let with_delta = ship(&mut app).0.y;

        // The same thrust and the same speed, written "per frame" on a 60 Hz monitor
        let (mut velocity, mut without_delta) = (0.0_f32, 0.0_f32);
        for _ in 0..fps as u32 {
            velocity = (velocity + THRUST / 60.0).min(MAX_SPEED);
            velocity *= (-DRAG / 60.0).exp();
            without_delta += velocity / 60.0;
        }
        println!("{fps:>4} fps: {with_delta:>6.1} px with the delta, {without_delta:>6.1} without");
        distances.push(with_delta);
    }
    for distance in &distances {
        assert!(
            (distance / distances[1] - 1.0).abs() < 0.03,
            "{distances:?}"
        );
    }
}
