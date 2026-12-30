// Does not compile, on purpose: error E0499. Two threads want to write the same list.
fn push(positions: &mut [f32]) {
    for position in positions {
        *position += 1.0;
    }
}

fn pull(positions: &mut [f32]) {
    for position in positions {
        *position -= 0.5;
    }
}

fn main() {
    let mut positions = vec![0.0; 1000];
    std::thread::scope(|scope| {
        scope.spawn(|| push(&mut positions));
        scope.spawn(|| pull(&mut positions));
    });
}
