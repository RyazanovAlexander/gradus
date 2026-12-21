The subject's part, for C++, whose toolchain is the one you can run: GCC 16.2 (`g++`) and Clang
23.1.8 (`clang++`), both on GCC's libstdc++ 16, with glibc 2.41. The standard is C++26, by
`-std=c++26`. Both compilers build of it pack indexing, `#embed`, structured bindings that
introduce a pack, `= delete("reason")`, `_` as a placeholder, `std::inplace_vector`,
`<generator>`, `<print>`, `std::flat_map`, `std::mdspan`, `std::views::concat` and
`std::stacktrace`, which links `stdc++exp`, as `<debugging>` does. GCC alone builds reflection
(`^^T`, `[: :]`, `<meta>`) with `-freflection`, contracts (`pre`, `post`, `contract_assert`) with
`-fcontracts`, a violation stopping the program by default, exceptions thrown and caught during
constant evaluation, and `<simd>`. `std::execution`, the senders, `<hive>` and `<linalg>` are in
neither library. `import std;` builds with both compilers, from libstdc++'s module. The course's
container has no network to download a library: a task builds with the standard library and
GoogleTest 1.18.0 with gMock, the library of tests in the image.
A lesson is a folder with its sources, its tests, a `CMakeLists.txt` and a `CMakePresets.json`,
built by CMake 4.5.2 and Ninja 1.13.2. Its `CMakePresets.json` includes the kit's presets:
`{"version": 10, "include": ["/usr/local/share/cpp-lesson/CMakePresets.json"]}`. Each of them is a
configure, build, test and workflow preset of one name, C++26, Debug, with
`-Wall -Wextra -Wpedantic` and warnings as errors, building in `/tmp/cpp-build/` under the
lesson's path and its own name, out of the lesson's folder: `clang`, Clang with AddressSanitizer
and UndefinedBehaviorSanitizer, which also links the lesson's `compile_commands.json` to its build;
`gcc`, the same with GCC; `clang-tsan` and `gcc-tsan`, with ThreadSanitizer; and `valgrind`, GCC
with no sanitizer, each test run under Valgrind's Memcheck, which fails it on an error or a leak.
`cmake --workflow --preset=clang` configures, builds and runs the lesson's tests by one of them;
`ctest --preset=clang` runs the tests built again; and
`cmake -P /usr/local/share/cpp-lesson/check.cmake` runs the workflows `clang`, `gcc`, `clang-tsan`
and `gcc-tsan` one after another and stops at the first that fails, so a lesson of what GCC alone
builds is checked by the `gcc` presets. A workflow removes the builds of the other lessons, and
the container's `/tmp` is emptied when it stops; the next workflow builds anew. A lesson's
`CMakeLists.txt` starts by `cmake_minimum_required(VERSION 4.5)` and
`project(name LANGUAGES CXX)`, finds GoogleTest by `find_package(GTest REQUIRED)`, calls
`enable_testing()`, builds its code — a module by
`target_sources(target PUBLIC FILE_SET CXX_MODULES FILES name.cppm)` —, links its test by
`target_link_libraries(test_name PRIVATE GTest::gtest_main)`, and registers it by
`include(GoogleTest)` and `gtest_discover_tests(test_name)`, without which CTest finds no test and
the workflow fails; a source that imports `std` needs
nothing more, and a flag of one compiler goes in by `target_compile_options`. A lesson's sources
and tests lie at its top, beside its `CMakeLists.txt`: Ctrl+Enter and the debugger of the IDE take
the folder of the open file for the lesson's. A test of
GoogleTest includes `<gtest/gtest.h>` before any `import`, and its cases are `TEST(Suite, Name)`.
A program the lesson builds runs by CTest, or under `valgrind` when `g++` built it in the lesson's
folder: a program named by its path alone is not on the list of commands. `g++` and `clang++` on
the list take their flags before their files, so they compile, check (`-fsyntax-only`), or show a
file's assembly (`-S`) or what the preprocessor made of it (`-E`); a program that links a library,
as a test links GoogleTest, is built by CMake.
AddressSanitizer, with its leak checker, and UndefinedBehaviorSanitizer work with both compilers.
ThreadSanitizer reports a data race between threads, `std::thread` and `std::jthread` among them,
with the two accesses and their stacks, and fails the test; where a mutex or atomics of acquire
and release order the threads, it reports none. It starts a program once more with address
randomization off, which the container allows, as gdb does for the program it debugs.
MemorySanitizer needs every library of a program built with it, and libstdc++ of the image is not.
Valgrind 3.27.1 has Memcheck, and Helgrind and DRD (`--tool=helgrind`, `--tool=drd`), which find a
data race between threads that no lock orders; it runs a program built with no sanitizer.
clang-tidy finds a lesson's commands by its `compile_commands.json`, once the `clang` preset has
built it. clang-tidy 23 runs the checks `--checks=` names, as
`--checks=clang-analyzer-*,bugprone-*,modernize-*`, and none by default; of a lesson that imports
`std`, `bugprone-*` also reports libstdc++'s `std.cc`, a file no lesson changes.
`clang-format --dry-run --Werror` reports a file whose format differs from its style: LLVM's, two
spaces an indent, unless a `.clang-format` of its folder or above says another.
The IDE has clangd, which sees a lesson's modules and `import std;` by its `compile_commands.json`,
and reads `-std=c++26 -Wall -Wextra -Wpedantic` for a file with none; and CodeLLDB, whose
configuration of debugging runs the program of the `clang` build named as the open file,
`test_name` for `test_name.cpp`. Ctrl+Enter in a C++ file runs `cmake --workflow --preset=clang`
of its folder in the IDE's terminal, where `gdb` debugs a program too.
An object's life from its constructor to its destructor as scopes close, ownership passing between
`unique_ptr`s, a vector growing and moving its elements, the instantiation of a template, a
coroutine suspending and resuming, threads taking a mutex in turn are mechanisms better seen in
motion, on a page of the lesson (`show_page`), than in one picture.
