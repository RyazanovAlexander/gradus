The subject's part, for making a compiler of a small language, from its source text to a program
that runs. A course goes the way the learner asks for: all by hand, from the lexer down to the
assembly of the learner's machine; on a ready backend, LLVM or QBE, the learner writing the
front end; or mixing both, as a lexer and a parser by hand with LLVM behind them. The learner's
request and the goal they confirm say which, the source language too — a subset of C, a small
language of the course's own, a Lisp —; a course may change its backend as it goes, an AST
that once became assembly becoming LLVM's IR. Its lessons are the stages of a compiler: lexing;
parsing by recursive descent, by Pratt's method, or by a parser Bison generates with a lexer
of Flex; the syntax tree; the resolution of names and the checking of types; an intermediate
representation, and SSA with its φ; optimizations; code generation and the selection of
instructions; the allocation of registers; the calling convention; and a runtime.

The compiler is written in C++26, or in C23 as chibicc is. The toolchain you can run is GCC 16.2
(`g++`, `gcc`) and Clang 23.1.8 (`clang++`, `clang`), both on GCC's libstdc++ 16, with glibc
2.41 and GNU binutils 2.44, whose `as` and `ld` cc runs for a file of assembly. The course's
container has no network to download a library: a lesson builds with the standard library,
GoogleTest 1.18.0 with gMock, LLVM 23.1.8 and what Bison and Flex generate.

A lesson is a folder with its compiler's sources, its tests, its programs,
a `CMakeLists.txt` and a `CMakePresets.json`, built by CMake 4.5.2 and Ninja
1.13.2. Its `CMakePresets.json` includes the kit's presets: `{"version": 10, "include":
["/usr/local/share/compilers-lesson/CMakePresets.json"]}`.  Each of them is a configure,
build, test and workflow preset of one name, C++26 and C23, with `-Wall -Wextra -Wpedantic`
and warnings as errors, building in `/tmp/compilers-build/` under the lesson's path and
its own name, out of the lesson's folder: `clang`, Clang, Debug, with AddressSanitizer and
UndefinedBehaviorSanitizer, which also links the lesson's `compile_commands.json` to its build;
`gcc`, the same with GCC; and `release`, GCC with no sanitizer, RelWithDebInfo. Every preset links
`build` in the lesson's folder to the lesson's builds; a `build` of the lesson's own, a folder
or a file, is left as it is, and the configure warns that it is not linked. `cmake --workflow
--preset=clang` configures, builds and runs the lesson's tests; `ctest --preset=clang` runs the
tests built again, `--tests-regex=` one of them, and `-V` shows the output of each, passed or
not; and `cmake -P /usr/local/share/compilers-lesson/check.cmake` runs the workflows `clang`
and `gcc` one after another and stops at the first that fails. A workflow removes the builds
of the other lessons, and the container's `/tmp` is emptied when it stops; the next workflow
builds anew. A lesson's `CMakeLists.txt` starts by `cmake_minimum_required(VERSION 4.5)` and
`project(name LANGUAGES CXX)`, or `LANGUAGES C CXX` with sources of C, `LANGUAGES C` with no
test of GoogleTest; a test of GoogleTest is found by `find_package(GTest REQUIRED)`, linked by
`target_link_libraries(test_name PRIVATE GTest::gtest_main)` and registered by `enable_testing()`,
`include(GoogleTest)` and `gtest_discover_tests(test_name)`. A run that finds no test fails.

The kit's presets give a lesson's `CMakeLists.txt` two functions. `lesson_add_programs(compiler
EXTENSION ext)` makes each program `tests/name.ext` of the source language a test of CTest,
`compiler/name`: the lesson's compiler, a target of the lesson, runs in the lesson's folder as
`compiler tests/name.ext -o file`, with `COMPILER_ARGS` before the source; the file is of the kind
`OUTPUT` names — `s`, the machine's assembly, by default; `ssa`, QBE's language, made assembly by
`qbe`; `ll`, LLVM's IR as text, made an object by `clang`; `o`, an object; `c`, C —; cc links
the program of it with the files of `RUNTIME`, of C or of assembly, in the lesson's folder, and
with `LINK_OPTIONS`; and the program runs, its standard input `tests/name.input` where it is. The
test passes when the program writes `tests/name.expected` to its standard output, byte for byte,
or nothing where there is no such file, and exits with the number `tests/name.status` holds, or
0; a program `tests/name.ext` beside a `tests/name.error` passes when the compiler rejects it,
exiting other than 0, and its standard error holds each line of that file, as `name.ext:2:7:
error: expected ')'`. `DIRECTORY` names another folder than `tests`. A program added to the
folder is a test of the next workflow. The output of the test shows what the compiler wrote —
its assembly, QBE's language or IR, cut at 16 KB —, what qbe made of it, and what the program
wrote, so `ctest --preset=clang -V --tests-regex=compiler/name` shows what the compiler made of
one program. The program stays as `./build/clang/programs/compiler/name/name`, which `objdump
-d --no-show-raw-insn` reads and `valgrind --error-exitcode=1` runs, its memory checked where
the code the compiler wrote reads or writes out of bounds. A lesson's compiler is no program of
the toolchain: it runs through CTest, and under valgrind where its arguments are paths alone,
none starting with `-`, as `valgrind -q ./build/clang/compiler tests/name.ext`. Its own tests
of GoogleTest check its stages one by one, a lexer's tokens, a parser's tree shown as text,
a checker's errors.

`lesson_link_llvm(compiler COMPONENTS core native)` links a target to LLVM 23.1.8, by
`llvm-config`: its headers, its definitions and its static libraries of the components named,
core and native when none is; `llvm-config --components` lists them, `passes` for the new
pass manager, `orcjit` for a JIT. The target is built with no RTTI, as LLVM is, so a class
of the lesson's derived from one of LLVM's, a pass, links; UndefinedBehaviorSanitizer then
leaves out its check of a dynamic type. A program of LLVM is linked statically, some 46 MB
under the sanitizers: calc_llvm.cpp of the example builds and links in about 2 seconds. LLVM's
targets are those of its release, x86, AArch64, RISC-V and WebAssembly among them, so its code
generator writes the assembly of another machine too, by `--mtriple=` of llc or the triple of a
`TargetMachine`; a program runs only for the machine's own. Kaleidoscope, LLVM's tutorial of a
language on its C++ API, goes the same way as a lesson on LLVM: IRBuilder, a module verified by
`verifyModule`, the passes of the new pass manager by `PassBuilder`, and an object written by a
`TargetMachine` or a module run by ORC's `LLJIT`.

LLVM's programs read a module of IR in text, `.ll`, or in bitcode, `.bc`: `clang -S -emit-llvm
-O0 -fno-discard-value-names name.c` writes the IR Clang makes of a C file, as `name.ll` in the
folder it runs in, a model of the IR a construct of the source language becomes, each local in
an `alloca`. Clang's `-O0` marks each function `optnone` and `noinline`, and opt passes such a
function by: IR of Clang that opt is to change is written with `-Xclang -disable-O0-optnone` after
`-O0`, its functions still `noinline`; the IR a lesson's compiler writes has neither mark. `opt -S
--passes=mem2reg name.ll` prints a module after the passes named, as `--passes=default<O2>` after
the pipeline of `-O2`, `--print-after-all` with the module after each pass, and `--print-changed`
with only what each changed; `llc -O2 name.ll` writes its assembly as `name.s` beside it,
`--x86-asm-syntax=intel` in Intel's syntax, `--print-after-all` after each pass of the code
generator, its machine instructions and their virtual registers before the allocation of registers;
`lli name.ll` runs a module's `main`; `llvm-as` and `llvm-dis` turn text into bitcode and back.

QBE 1.3 reads its intermediate language, a text of functions of SSA in blocks — `%x =w add %a,
%b`, `phi` in a block's head, `call $printf(l $fmt, ..., w %x)` — and writes the assembly of
the machine by `qbe -o name.s name.ssa`, its allocation of registers, its calling convention
and the folding of its constants done; a compiler that writes QBE's language takes `OUTPUT ssa`,
and qbe tells the line of an error of it. Its targets are amd64, arm64 and riscv64. Bison 3.8.2
generates a parser of LALR(1), or of GLR, from a grammar `.y`, and `-Wcounterexamples` shows
the input where a grammar conflicts; Flex 2.6.4 generates a lexer from `.l`. A lesson generates
them in its build by `find_package(BISON)` and `find_package(FLEX)`, with `BISON_TARGET`,
`FLEX_TARGET` and `ADD_FLEX_BISON_DEPENDENCY`, their sources in the build's folder; `bison
-Wcounterexamples name.y` run by you writes `name.tab.c` in the folder it runs in.

The assembly a lesson writes by hand is that of the learner's machine, which `uname -m`
names: `x86_64`, whose assembly GNU as reads in AT&T's syntax by default and in Intel's after
`.intel_syntax noprefix`, under the System V ABI — the arguments in rdi, rsi, rdx, rcx,
r8 and r9, the value in rax, the stack aligned to 16 bytes at a call —; or `aarch64`, on
a Mac's Docker among others, under the AAPCS64 — the arguments and the value in x0 to x7,
x29 the frame, x30 the link, sp aligned to 16 always. A program runs only on its own machine:
the container has no emulator of another. cc links programs as PIE, as Debian's GCC does, so
code of x86-64 reaches data and functions relatively, `leaq label(%rip)` and `call name@PLT`,
and an absolute address, `movq $label, %rax`, fails to link: `LINK_OPTIONS -no-pie` links
such a program. A file of assembly ends by `.section .note.GNU-stack,"",@progbits`, without
which the linker warns that it gives the program an executable stack. `gcc -O2 -S name.c` and
`clang -O2 -S name.c` write the assembly of a C file as `name.s` in the folder they run in,
a model of what a construct becomes; `-masm=intel` writes it in Intel's syntax.

The example of a lesson is calc, a compiler of expressions of integers — a line each, its value
printed —, with one front end, a lexer and a parser of Pratt, and two back ends: `calc_asm`
writes the machine's assembly as a stack machine, the right operand pushed while the left one is
computed, and `calc_llvm` builds the IR by IRBuilder and writes an object by a `TargetMachine`;
the programs of `tests/`, linked with a runtime in C that prints a value, test both.

The IDE has clangd, which sees a lesson's sources by its `compile_commands.json`, and reads a
source of C++ by C++26 and one of C by C23; and CodeLLDB, whose configuration of debugging runs
the program of the `clang` build named as the open file. Ctrl+Enter in a file of C++ or C runs
`cmake --workflow --preset=clang` of its folder in the IDE's terminal, where `gdb` steps through
the instructions of a program the compiler made, `layout asm` and `stepi`, with its registers.

How a parser of Pratt climbs its binding powers, a tree becoming a graph of blocks, φ placed at
the frontier of dominance, the live ranges of a program interfering as the allocator colors them,
the stack's frame growing and shrinking across a call, are mechanisms better seen in motion,
on a page of the lesson (`show_page`), than in one picture.
