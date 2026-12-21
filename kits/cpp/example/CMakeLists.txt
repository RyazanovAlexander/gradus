# The lesson's build: the module bounded_queue, and its tests of GoogleTest, which CTest runs. The
# kit's presets, which CMakePresets.json includes, choose the compiler, the standard and the
# sanitizers: `cmake --workflow --preset=clang` builds and runs the tests with Clang, and
# `cmake -P /usr/local/share/cpp-lesson/check.cmake` with both compilers, with AddressSanitizer
# and UndefinedBehaviorSanitizer and then with ThreadSanitizer.
cmake_minimum_required(VERSION 4.5)
project(bounded_queue LANGUAGES CXX)

find_package(GTest REQUIRED)
enable_testing()

add_library(bounded_queue)
target_sources(bounded_queue PUBLIC FILE_SET CXX_MODULES FILES bounded_queue.cppm)

add_executable(test_bounded_queue test_bounded_queue.cpp)
target_link_libraries(test_bounded_queue PRIVATE bounded_queue GTest::gtest_main)

include(GoogleTest)
gtest_discover_tests(test_bounded_queue)
