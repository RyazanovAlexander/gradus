//! The example of the Rust kit: a lesson's task, a counter that threads add to at the same time,
//! solved, and the test that checks it as the tutor checks a solution, by `cargo test`.

use std::sync::{Arc, Mutex};
use std::thread;

/// Adds one from each of `threads` threads, `times` times each, to a counter they share, and gives
/// what it counted.
pub fn count(threads: usize, times: usize) -> usize {
    let counter = Arc::new(Mutex::new(0));
    let handles: Vec<_> = (0..threads)
        .map(|_| {
            let counter = Arc::clone(&counter);
            thread::spawn(move || {
                for _ in 0..times {
                    *counter.lock().unwrap() += 1;
                }
            })
        })
        .collect();
    for handle in handles {
        handle.join().unwrap();
    }
    *counter.lock().unwrap()
}

#[cfg(test)]
mod tests {
    use super::count;

    /// Threads that add at the same time lose no addition.
    #[test]
    fn counts_what_many_threads_add() {
        assert_eq!(count(64, 100), 6400);
    }
}
