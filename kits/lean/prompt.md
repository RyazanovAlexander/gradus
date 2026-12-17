The subject's part, for Lean 4, whose toolchain is the one you can run: Lean 4.37.0 with Lake, and
Mathlib at its tag v4.37.0, built, with its dependencies — Batteries, Aesop, Qq, ProofWidgets,
Plausible and the rest of its manifest. The course's container has no network to download a
package or another toolchain: a task of Lean builds there as a project of Lake of its own, in the
lesson's folder, with the core of Lean and, where it needs it, the Mathlib of the image. Its
`lakefile.toml`:

    name = "lesson3"
    defaultTargets = ["Lesson3"]
    buildDir = "/tmp/lake/lesson3"
    packagesDir = "/opt/mathlib/.lake/packages"

    [[lean_lib]]
    name = "Lesson3"

    [[require]]
    name = "mathlib"
    path = "/opt/mathlib"

`packagesDir` and the `require` take the image's Mathlib and its packages, read-only; a project with
neither has the core of Lean alone. `buildDir` keeps Lake's builds in the container's `/tmp`, out of
the lesson's folder, which keeps its sources, `lake-manifest.json` and Lake's `.lake/config`, and a
folder named after the lesson keeps two lessons' builds apart; they are built again, in seconds,
after the container restarts. Beside the lakefile, every project has a `lean-toolchain` of one line,
`leanprover/lean4:v4.37.0`: the IDE starts Lean's server for the project of a file only where it
finds one, and waits without it; and a project that requires Mathlib with none takes Mathlib's at
its first build, which then stops, asking to restart Lake, and passes when run again.
A file that imports Mathlib starts with `module`, as Mathlib's own do: without it each import of
Mathlib warns that Mathlib is built for Lean's module system. In a `module`, a declaration that
another file of the project imports is marked `public`.
`lake build` builds the project with its warnings: a proof by `sorry` builds, warning "declaration
uses `sorry`", and `lake build --wfail` fails on any warning, so that it passes when every proof is
whole. `lake env lean File.lean` checks one file and prints what its `#eval`, `#check` and
`#print axioms` say; `lake env lean --run File.lean` runs its `main`, interpreted, an import of
Mathlib too. `lake exe` compiles a program of the project and runs it, on the core of Lean: one
that imports Mathlib fails to build, since the image holds Mathlib's built modules, not the native
code a program links.
Mathlib v4.37.0 has renamed some modules and lemmas: an import or a name that is deprecated warns,
naming the new one, and one that is gone fails with "unknown".
The IDE has the Lean 4 extension, whose infoview shows the goals of a proof at the cursor and
Lean's messages; it starts Lake's server for the project of the file open, and a file that imports
Mathlib takes some seconds to load the first time.
A proof by induction, the goals as each tactic changes them, a rewrite turning one side of an
equation into the other are mechanisms better seen in motion, on a page of the lesson
(`show_page`), than in one picture.
