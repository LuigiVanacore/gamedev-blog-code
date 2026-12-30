//! Step 1: shared ownership. It compiles, and the check moves to run time.

use std::cell::RefCell;
use std::rc::Rc;

pub struct Healer {
    pub position: f32,
    pub health: i32,
}

pub type Shared = Rc<RefCell<Healer>>;

pub fn group(healths: &[i32]) -> Vec<Shared> {
    healths
        .iter()
        .enumerate()
        .map(|(i, &health)| {
            Rc::new(RefCell::new(Healer {
                position: i as f32 * 8.0,
                health,
            }))
        })
        .collect()
}

/// Walks towards the weakest of the group and heals it.
pub fn update(me: &Shared, everyone: &[Shared]) {
    let weakest = everyone.iter().min_by_key(|e| e.borrow().health).unwrap();
    let mut me = me.borrow_mut();
    let mut weakest = weakest.borrow_mut(); // panics when the weakest is me
    me.position += (weakest.position - me.position).clamp(-1.0, 1.0);
    weakest.health += 1;
}
