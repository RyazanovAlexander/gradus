# The lesson's build: calc's front end, calc.cpp, its tests of GoogleTest, and its two compilers,
# calc_asm, which writes the machine's assembly by hand, and calc_llvm, which builds LLVM's IR and
# writes an object by LLVM, linked to LLVM by the kit's lesson_link_llvm. lesson_add_programs makes
# each program of tests/ a test of each compiler: compiled, linked with runtime.c, run, and its
# output compared with its .expected. The kit's presets, which CMakePresets.json includes, choose
# the compiler, the standard and the sanitizers: `cmake --workflow --preset=clang` builds them with
# Clang's AddressSanitizer and UndefinedBehaviorSanitizer and runs the tests, and
# `cmake -P /usr/local/share/compilers-lesson/check.cmake` does so with Clang and with GCC.
cmake_minimum_required(VERSION 4.5)
project(calc LANGUAGES CXX)

find_package(GTest REQUIRED)
enable_testing()

add_library(calc_front STATIC calc.cpp)

add_executable(calc_asm calc_asm.cpp)
target_link_libraries(calc_asm PRIVATE calc_front)

add_executable(calc_llvm calc_llvm.cpp)
target_link_libraries(calc_llvm PRIVATE calc_front)
lesson_link_llvm(calc_llvm COMPONENTS core native)

add_executable(test_calc test_calc.cpp)
target_link_libraries(test_calc PRIVATE calc_front GTest::gtest_main)
include(GoogleTest)
gtest_discover_tests(test_calc)

lesson_add_programs(calc_asm EXTENSION calc RUNTIME runtime.c)
lesson_add_programs(calc_llvm EXTENSION calc OUTPUT o RUNTIME runtime.c)
