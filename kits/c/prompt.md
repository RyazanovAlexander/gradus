The subject's part, for C, whose toolchain is the one you can run: GCC 16.2 (`gcc`, which `cc`
is too) and Clang 23.1.8 (`clang`), with glibc 2.41, whose `<threads.h>` and POSIX a task may use.
The standard is C23, by `-std=c23`; both compilers also take `-std=c2y`, the next standard's
draft, which each implements in part. The course's container has no network to download a
library: a task builds with the C library and Unity, the library of tests in the image.
A lesson is a folder with its sources, its tests and a `Makefile`. A test of Unity includes
`<unity.h>`, defines `setUp` and `tearDown`, runs its `test_` functions by `RUN_TEST` between
`UNITY_BEGIN()` and `UNITY_END()` in its `main`, and links with `-lunity` after its sources. A
program the lesson builds runs by a target of its `Makefile` or under `valgrind`, as
`valgrind ./test_name`: make runs what its recipes say, and a program named by its path alone is
not on the list of commands. `gcc` and `clang` on the list take their flags before their files, so
they compile, or show a file's assembly (`-S`) or what the preprocessor made of it (`-E`); a
program that links a library, as a test links Unity, is built by the `Makefile`.
make's own default `CC` is `cc`; a variable given on its command line, as `make test CC=clang`,
wins over the `Makefile`'s.
AddressSanitizer, with its leak checker, and UndefinedBehaviorSanitizer work with both compilers
(`-fsanitize=address,undefined`), and `gcc -fanalyzer` reports what GCC's static analyzer finds.
ThreadSanitizer (`-fsanitize=thread`, both compilers) reports a data race between threads of POSIX,
`pthread_create`, with the two accesses and their stacks, and exits with 66; where a lock or
atomics of acquire and release order the threads, it reports none. It does not follow a thread that
`thrd_create` of `<threads.h>` starts: a program that starts one stops under it with a SEGV in its
runtime, so a lesson checked by it makes its threads by `pthread_create`. MemorySanitizer
(`-fsanitize=memory`) is Clang's alone and reports a read of memory nothing has written. Both
start a program once more with address randomization off, which the container allows, as gdb does
for the program it debugs. Valgrind 3.27.1 has Memcheck, and Helgrind and DRD (`--tool=helgrind`,
`--tool=drd`), which find a data race between threads that no lock orders; on threads ordered by
atomics alone, acquire and release, they report races that are none. Valgrind runs a program built
with no sanitizer: one built with AddressSanitizer stops at its start under it.
clang-tidy and clangd read a lesson's flags from a `compile_flags.txt` in its folder, a flag a line;
with none, clang-tidy takes them from `--extra-arg=` and says it found no compilation database.
clang-tidy 23 runs the checks `--checks=` names, as `--checks=clang-analyzer-*,bugprone-*`, and
none by default. `clang-format --dry-run --Werror` reports a file whose format differs from its
style: LLVM's, two spaces an indent, unless a `.clang-format` of its folder or above says another.
The IDE has clangd, which reads `-std=c23 -Wall -Wextra -Wpedantic` for a file of a folder with no
`compile_flags.txt`, and CodeLLDB, whose configuration of debugging runs the program named as the
open file, `test_name` for `test_name.c`, from its folder. Ctrl+Enter in a C file runs `make test`
of its folder in the IDE's terminal, where `gdb` debugs a program too.
A pointer stepping through an array, the frames of the stack as calls nest, the heap as blocks are
allocated and freed, a structure's padding, threads taking a mutex in turn are mechanisms better
seen in motion, on a page of the lesson (`show_page`), than in one picture.
