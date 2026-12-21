# The lesson's build: the counters of counters.hpp, their tests of GoogleTest, which CTest runs, the
# measure of Google Benchmark, bench_counters, and false_sharing, a program perf counts. The kit's
# presets, which CMakePresets.json includes, choose the compiler, the standard and the sanitizers:
# `cmake --workflow --preset=release` builds them with GCC's -O2 and runs the tests, and
# `cmake -P /usr/local/share/cpu-lesson/check.cmake` builds and tests them with Clang's
# AddressSanitizer and UndefinedBehaviorSanitizer, with the ThreadSanitizer of both compilers and
# with GCC's -O2.
cmake_minimum_required(VERSION 4.5)
project(false_sharing LANGUAGES CXX)

find_package(GTest REQUIRED)
find_package(benchmark REQUIRED)
enable_testing()

add_executable(test_counters test_counters.cpp)
target_link_libraries(test_counters PRIVATE GTest::gtest_main)

add_executable(bench_counters bench_counters.cpp)
target_link_libraries(bench_counters PRIVATE benchmark::benchmark_main)

add_executable(false_sharing false_sharing.cpp)

include(GoogleTest)
gtest_discover_tests(test_counters)
