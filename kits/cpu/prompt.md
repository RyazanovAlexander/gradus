The subject's part, for concurrency as the hardware and the kernel make it, whose lessons are
small programs the learner measures: a hypothesis, a measure, and an explanation of the result by
the caches, the barriers or the scheduler. The toolchain you can run is GCC 16.2 (`g++`, `gcc`)
and Clang 23.1.8 (`clang++`, `clang`), both on GCC's libstdc++ 16, with glibc 2.41. The main
language is C++26: `std::atomic` and `std::atomic_ref` with their orders of memory,
`std::atomic_thread_fence`, `std::jthread`, `std::latch` and `std::barrier`; C23 serves with
`<stdatomic.h>` and POSIX threads. The course's container has no network to download a library: a
task builds with the standard library, GoogleTest 1.18.0 with gMock, the library of tests, and
Google Benchmark 1.10.0, the library of measures, in the image.
A lesson is a folder with its sources, its tests, its measures, a `CMakeLists.txt` and a
`CMakePresets.json`, built by CMake 4.5.2 and Ninja 1.13.2. Its `CMakePresets.json` includes the
kit's presets: `{"version": 10, "include": ["/usr/local/share/cpu-lesson/CMakePresets.json"]}`.
Each of them is a configure, build, test and workflow preset of one name, C++26 and C23, with
`-Wall -Wextra -Wpedantic` and warnings as errors, building in `/tmp/cpu-build/` under the
lesson's path and its own name, out of the lesson's folder: `clang`, Clang, Debug, with
AddressSanitizer and UndefinedBehaviorSanitizer, which also links the lesson's
`compile_commands.json` to its build; `gcc`, the same with GCC; `clang-tsan` and `gcc-tsan`, Debug
with ThreadSanitizer; and `release` and `clang-release`, GCC and Clang with no sanitizer,
RelWithDebInfo, `-O2 -g` with the frame pointers kept: the builds a lesson measures. Every preset
links `build` in the lesson's folder to the lesson's builds, so that a program of the `release`
preset is `./build/release/name`, and a file a measure writes, given as `build/name`, lies out of
the lesson's files; a `build` of the lesson's own, a folder or a file, is left as it is, and the
configure warns that it is not linked. `cmake --workflow --preset=release` configures, builds and
runs the lesson's tests by one of them; `ctest --preset=release` runs the tests built again; and
`cmake -P /usr/local/share/cpu-lesson/check.cmake` runs the workflows `clang`, `clang-tsan`,
`gcc-tsan` and `release` one after another and stops at the first that fails. A workflow removes
the builds of the other lessons, and the container's `/tmp` is emptied when it stops; the next
workflow builds anew. A lesson's `CMakeLists.txt` starts by `cmake_minimum_required(VERSION 4.5)`
and `project(name LANGUAGES CXX)`, or `LANGUAGES C CXX` with sources of C, finds
`find_package(GTest REQUIRED)` and `find_package(benchmark REQUIRED)`, calls `enable_testing()`,
links its test by `target_link_libraries(test_name PRIVATE GTest::gtest_main)` and registers it by
`include(GoogleTest)` and `gtest_discover_tests(test_name)`, without which CTest finds no test and
the workflow fails; a measure links `benchmark::benchmark_main`, or `benchmark::benchmark` with a
`main` of its own. A test of GoogleTest calls C through a header whose declarations are in
`extern "C"`. A source of C that calls `sched_getcpu`, `pthread_setaffinity_np` or `CPU_SET`
defines `_GNU_SOURCE` before its first include, as C23 with no extensions declares them not; C++
has them as it is.
A program the lesson builds runs by a command that starts it: `perf stat`, `perf record`,
`valgrind --tool=cachegrind` or `taskset -c`, with the program's path and its arguments after
their flags, as `perf stat --event=cycles:u,instructions:u ./build/release/false_sharing adjacent`;
an argument of the program that starts with `-` is not taken there, so the lesson's program reads
words, and a flag of Google Benchmark, as `--benchmark_perf_counters=CYCLES,INSTRUCTIONS`, is given
by the measure's own `main` to `benchmark::Initialize`. A measure of Google Benchmark sets its
repetitions in its code, as `->Repetitions(10)->ReportAggregatesOnly(true)`, and reports their
mean, median, standard deviation and coefficient of variation; its CPU time is that of the thread
that runs it, so a measure of the threads it starts is read by its real time, `->UseRealTime()`.
`benchmark::DoNotOptimize` and `benchmark::ClobberMemory` keep the optimizer from removing what is
measured. With `--benchmark_perf_counters=` it counts the hardware's events by libpfm4 for each
iteration, the threads it starts among them; where the kernel opens no counter it says «Failed to
get a file descriptor for performance counter» and measures time alone. It starts a measure with
its addresses not randomized, which the container allows, and warns that the frequency of the CPU
scales, as on any laptop.
perf 7.3.4 counts what the kernel of the learner's machine allows a process of no privilege, by
its setting `perf_event_paranoid`, which perf names when it refuses. At 2, the default of most
kernels of Linux, it counts the events of the user's mode of the container's own processes and
adds `:u` to an event by itself: `cycles`, `instructions`, `cache-references`, `cache-misses`,
`branch-misses`, `L1-dcache-load-misses`, `task-clock`, and the processor's own events,
`perf list cache` and `perf list hw` among them. Measured on an AMD Zen 5 at 2: two threads adding
10⁸ times each, relaxed, to two counters of one line of the cache took 11.2 billion cycles and 41
million `cache-misses`; a line apart, 4.1 billion and 20 thousand; the instructions were 1.0
billion both times. `perf stat` with no event counts its default set by turns, the share of the
time each was counted in parentheses; four events named by `--event=` are counted all the time.
`perf stat --repeat=5` gives the mean and its spread. `context-switches` and `cpu-migrations` of
the user's mode are always 0: a program reads its switches from `voluntary_ctxt_switches` and
`nonvoluntary_ctxt_switches` of `/proc/self/status`, or by `getrusage`.
`perf record --output=build/perf.data` samples a program,
`perf report --stdio --input=build/perf.data` reads its functions, and
`perf annotate --stdio --input=build/perf.data` the instructions of each, with their share of the
samples; a sample lands on the instruction after the one that waited, so the cost of a `lock addq`
shows on the instruction that follows it. `perf record` takes stacks of calls by
`-g --user-callchains`, by the frame pointers the measured builds keep, or by
`--call-graph=dwarf --user-callchains`; with `-g` alone it asks for the kernel's stacks too and
fails, «Failure to open any events for recording». The events of the kernel's mode, the counters
of a CPU or of the whole machine — perf stat -a, perf top —, perf c2c and perf mem, which ask for
those of the machine, perf trace and the tracepoints stay out of the container's reach whatever
the setting. Where the kernel opens no event to a process of no privilege, as Debian's does at 3
and above, or on a machine whose processor gives the container no counter, perf says it has «No
permission to enable cycles:u event» or `<not supported>`: such a lesson measures by time and by
Cachegrind.
Valgrind 3.27.1's Cachegrind,
`valgrind --tool=cachegrind --cache-sim=yes --cachegrind-out-file=build/cachegrind.out ./build/release/name`,
runs a program in its model of the first level's caches of instructions and of data and of the
last level's, of the sizes of the learner's machine, and counts its reads, its writes and their
misses; `cg_annotate build/cachegrind.out` gives them by function and by line. It needs no counter
of the hardware. Its model is one hierarchy for all the threads, which it runs one at a time: it
shows what a layout, a stride or a working set larger than a cache costs, and not false sharing —
the two counters of one line above missed 15 thousand times under it. With no `--cache-sim=yes` it
counts the instructions alone. ThreadSanitizer, of the `clang-tsan` and `gcc-tsan` presets,
reports a data race between threads with the two accesses and their stacks, and none on atomics,
whatever their order.
`uname -m` gives the architecture, `nproc` the CPUs, `lscpu --caches` the sizes, the ways and the
line of each cache, `lscpu --extended` which core and which caches each CPU has, and
`lstopo-no-graphics --no-io` the tree of the machine: its nodes of NUMA, the caches of the last
level and the cores under each, and the two CPUs of a core with SMT. The numbers `P#` of lstopo are
those of Linux, which taskset, `sched_getcpu` and `pthread_setaffinity_np` take; a laptop has
one node of NUMA, and a processor may have more than one cache of the last level, each shared by
some of its cores alone. A program reads the same in `/sys/devices/system/cpu`, the line of the
cache in `cpu0/cache/index0/coherency_line_size`. The container sees every CPU of the machine.
`taskset -c 0,2 ./build/release/name` runs a program on the CPUs it names, and a program pins its
own thread by `pthread_setaffinity_np` on `std::jthread::native_handle()`. A scheduling of real
time and a priority above the default are refused: the container has no capability to raise them.
Measured: the two threads of one line of the cache, both on CPU 0, took 4.0 billion cycles, as a
line apart, since one core's cache holds the line.
`objdump -d -C --no-show-raw-insn --disassemble=main ./build/release/name` shows a function's
instructions, named with `-C` as objdump prints it, its parameters among them, as
`--disassemble=BM_Sum(benchmark::State&)`;
`g++ -std=c++26 -O2 -S name.cpp` writes the assembly of a file as `name.s` beside it, and the
command's output keeps its last 16 KB. Measured on x86-64, with both compilers: `fetch_add` of any
order is `lock add` or `lock xadd`, a `compare_exchange` `lock cmpxchg`, a store of
`memory_order_seq_cst` `xchg`, a store of release and a load of acquire or of seq_cst a plain
`mov`, and `atomic_thread_fence(memory_order_seq_cst)` `lock or` of 0 on the stack, not `mfence`.
On arm64 the orders of acquire and release are instructions of their own, `ldar` and `stlr`. A
litmus test is a program of relaxed atomics that runs two threads many times and counts the
outcomes: store buffering, two threads each storing one variable and loading the other, shows
both loads seeing 0 on x86-64; message passing, a flag stored after the data, shows the flag
without the data only on arm64, whose model orders less than x86-64's.
`std::hardware_destructive_interference_size` and its constructive twin are 64 on x86-64 with both
compilers; GCC warns of their use in a header, which the presets' warnings as errors make an
error, as their value changes with `-mtune`: a lesson aligns by a constant of its own, 64 as
`coherency_line_size` says, or uses them in a `.cpp`.
A measure on the learner's laptop is noisy: the frequency rises and falls with the heat, other
programs share the cores, and two CPUs of one core share its caches. A lesson repeats a measure —
the repetitions of Google Benchmark, `perf stat --repeat=` —, reads the median and the spread, pins
the threads where it compares cores, and compares results that differ by more than their spread; a
test of the lesson checks what the program computes, not its time.
The IDE has clangd, which sees a lesson's sources by its `compile_commands.json`, and reads a
source of C++ by C++26 and one of C by C23, with `-Wall -Wextra -Wpedantic` for a file with none;
and CodeLLDB, whose configuration of debugging runs the program of the `clang` build named as the
open file, `test_name` for `test_name.cpp`. Ctrl+Enter in a file of C++ or C runs
`cmake --workflow --preset=clang` of its folder in the IDE's terminal, where `gdb` debugs a
program too.
A line of the cache passing between two cores in the states of MESI as each writes, a store
waiting in a core's buffer while a load passes it, the threads of a spinlock spinning while a
futex sleeps, the scheduler moving a thread from core to core are mechanisms better seen in
motion, on a page of the lesson (`show_page`), than in one picture.
