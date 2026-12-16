The subject's part, for Rust, whose toolchain is the one you can run: Rust 1.100.1 with cargo,
clippy and rustfmt. The course's container has no network to download a crate: a task of Rust
builds there as a crate of its own, a `Cargo.toml` of `edition = "2024"` with no `[dependencies]`,
with the standard library. cargo builds into a folder of the course's container, not the
lesson's, which keeps the crate's sources and its `Cargo.lock`.
`cargo test` runs a crate's tests; `cargo test -- --nocapture` shows what they print, and
`cargo test -- --exact tests::name` runs one: the name of a test comes after every flag, those
after `--` too, as in `cargo test -- --nocapture tests::name`.
`cargo clippy --all-targets -- -Dwarnings` and `cargo fmt --check` judge the code as Rust's own
tools do.
The IDE has rust-analyzer, which finds a crate at the root of the workspace and in each folder
just below it, and CodeLLDB, which debugs a test from the lens above it.
Ownership moving between bindings, a borrow and how long it lives, threads sharing an
`Arc<Mutex<T>>`, a value dropped at the end of its scope are mechanisms better seen in motion, on a
page of the lesson (`show_page`), than in one picture.
