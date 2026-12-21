The subject's part, for Rattle, whose toolchain is the one you can run: Rattle and AnTT at the commit
3237c14 of github.com/anthropics/rattle, its first, a research preview published on 2026-12-17,
with Bazel 9.3.1, which builds and proves a crate. Rattle and AnTT are newer than what you were
taught: what you know of them comes from their own documents, which `rattle-doc` prints in the
course's container — `rattle-doc` lists them, `rattle-doc NAME` prints one or, if it is long, its
headings, and `rattle-doc NAME WORDS` the section whose heading has the words. `rattle-skill` is
the authors' page for a model that writes and proves Rattle, and `antt-skill` the same for AnTT;
`guide` is the language, `errors` the messages and open goals of a build, `lemmas` the library's
lemmas, `tests` the tests of a crate, `dialect` the Rust dialect, `contracts` every clause of a
contract, `core` and `std` the standard library, `primer` and its parts AnTT itself. `rattle-doc search
WORD` prints the lemmas and definitions of the libraries whose names have the word, the search
`rattle-skill` makes before a lemma is proved, and `rattle-doc fn NAME` the contract of each
function of Rattle's library of that name. A file those documents name, of Rattle's repository,
is in the image, not in the workspace: `read_file` does not reach it, and no command but
`rattle-doc` prints it. A command runs in a lesson's folder, so `rattle-doc` too runs from the
first lesson's opening on, not before.

A task of Rattle is a module of Bazel of its own, in the lesson's folder: one crate, of the folders
`src/` — its code and contracts in `.rt` files, `src/lib.rt` for a library and `src/main.rt` for a
program —, `specs/` — the definitions of AnTT its contracts name —, `proofs/` — its proofs —, and
two files of Bazel. `MODULE.bazel` is the same in every lesson, the image's Rattle at its path:

    bazel_dep(name = "rattle")
    local_path_override(module_name = "rattle", path = "/opt/rattle/rattle")

`BUILD.bazel` names the crate, its kind, the crates it uses, and the target of its tests:

    load("@rattle//bazel:rules.bzl", "rattle_library", "rattle_test")

    rattle_library(name = "lesson", deps = ["@rattle//library/std"])

    rattle_test(name = "lesson_test", crate = ":lesson")

`rattle_binary` is a crate with `src/main.rt`. The container has no network: a crate uses Rattle's
library alone, and the module no other module of Bazel.

`bazel build :lesson` compiles the crate and proves it, its `#[test]` functions too: it passes only
when every goal is proved, and prints each open goal with the facts known there and the name its
answer takes. `bazel run :lesson.dev` rechecks only what changed since its last run, faster, and
gives no verdict; `bazel run :lesson` runs a program, `bazel test :lesson_test` runs the tests,
and `bazel test ...` builds, proves and tests every target of the folder. A `?` in a proof is a
hole whose goal the build prints. The image holds Rattle's library proved: a lesson's first build
takes some seconds, while Bazel starts and takes the library from its cache, and a crate of a
lesson is proved in seconds more. A command that comes while the container's first start of a new
image copies those caches into the volume, a minute or so, waits for them, saying so, and the wait
counts in its time: one killed at its limit then is run again. Bazel keeps its builds in that
volume, out of the lesson's folder, which keeps the crate's files alone, in one place for every
lesson of the course: a command in another lesson's folder than the last restarts Bazel, some
seconds more.

The IDE highlights `.rt` as Rust and `.antt` by AnTT's grammar; it has no language server of
either, so the goals of a proof are read in the output of a build, in its terminal.
A borrow and how long it lives, a loop invariant holding at each turn, the goals a build leaves and
how each answer closes one are mechanisms better seen in motion, on a page of the lesson
(`show_page`), than in one picture.
