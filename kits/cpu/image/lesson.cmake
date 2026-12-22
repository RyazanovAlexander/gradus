# Included at the lesson's project() by every preset of the kit of the hardware's concurrency. The
# builds of a lesson lie in /tmp/cpu-build/ under the lesson's path and the preset's name, and /tmp
# is the container's tmpfs, a gibibyte: the builds of every other lesson, each a folder of a
# CMakeCache.txt, are removed, so that a course of many lessons on one open page does not fill it.
# A link build in the lesson's folder leads to the lesson's builds, so that a program a preset
# built is named by a path inside the lesson's folder, as ./build/release/name, by the commands
# that run it, and a file a measure writes, a record of perf or of Cachegrind, lies out of the
# lesson's files there; the snapshot of a lesson names a link and does not follow it. The preset
# clang also links the lesson's compile_commands.json to its build's, so that clangd and
# clang-tidy find the commands of the lesson by the lesson's folder. A link of an earlier build is
# replaced, and a link whose build is gone, as /tmp is after the container stops, waits for the
# next. A build of the lesson's own, a folder `cmake -B build` makes or a file, is left as it is,
# and the configure says so.
get_filename_component(lesson_builds "${CMAKE_BINARY_DIR}" DIRECTORY)
file(GLOB_RECURSE caches LIST_DIRECTORIES false "/tmp/cpu-build/*/CMakeCache.txt")
foreach(cache IN LISTS caches)
    get_filename_component(build "${cache}" DIRECTORY)
    get_filename_component(builds "${build}" DIRECTORY)
    if(NOT builds STREQUAL lesson_builds)
        file(REMOVE_RECURSE "${build}")
    endif()
endforeach()
if(EXISTS "${CMAKE_SOURCE_DIR}/build" AND NOT IS_SYMLINK "${CMAKE_SOURCE_DIR}/build")
    message(WARNING "${CMAKE_SOURCE_DIR}/build is a file of the lesson's own, so it is not linked to the lesson's builds, which lie in ${lesson_builds}: rename it, and the next configure links build.")
else()
    file(CREATE_LINK "${lesson_builds}" "${CMAKE_SOURCE_DIR}/build" SYMBOLIC)
endif()
if(CPU_LESSON_LINK_COMMANDS)
    file(CREATE_LINK "${CMAKE_BINARY_DIR}/compile_commands.json" "${CMAKE_SOURCE_DIR}/compile_commands.json" SYMBOLIC)
endif()
