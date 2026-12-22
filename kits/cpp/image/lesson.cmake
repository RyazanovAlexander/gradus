# Included at the lesson's project() by every preset of the C++ kit. The builds of a lesson lie in
# /tmp/cpp-build/ under the lesson's path and the preset's name, and /tmp is the container's tmpfs,
# a gibibyte, where a lesson's four builds of its check take about 200 MB: the builds of every
# other lesson, each a folder of a CMakeCache.txt, are removed, so that a course of many lessons on
# one open page does not fill it. The preset clang also links the lesson's compile_commands.json
# to its build's, so that clangd and clang-tidy find the commands of the lesson, its modules among
# them, by the lesson's folder: a link of an earlier build is replaced, and a link whose build is
# gone, as /tmp is after the container stops, waits for the next.
get_filename_component(lesson_builds "${CMAKE_BINARY_DIR}" DIRECTORY)
file(GLOB_RECURSE caches LIST_DIRECTORIES false "/tmp/cpp-build/*/CMakeCache.txt")
foreach(cache IN LISTS caches)
    get_filename_component(build "${cache}" DIRECTORY)
    get_filename_component(builds "${build}" DIRECTORY)
    if(NOT builds STREQUAL lesson_builds)
        file(REMOVE_RECURSE "${build}")
    endif()
endforeach()
if(CPP_LESSON_LINK_COMMANDS)
    file(CREATE_LINK "${CMAKE_BINARY_DIR}/compile_commands.json" "${CMAKE_SOURCE_DIR}/compile_commands.json" SYMBOLIC)
endif()
