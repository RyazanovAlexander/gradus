# Included at the lesson's project() by every preset of the compilers kit. The builds of a lesson
# lie in /tmp/compilers-build/ under the lesson's path and the preset's name, and /tmp is the
# container's tmpfs, a gibibyte: the builds of every other lesson, each a folder of a
# CMakeCache.txt, are removed, so that a course of many lessons on one open page does not fill it.
# A link build in the lesson's folder leads to the lesson's builds, so that a program a preset
# built, and a program its compiler made, is named by a path inside the lesson's folder, as
# ./build/clang/programs/calc_asm/sum/sum, by the commands that run it; the snapshot of a lesson
# names a link and does not follow it. The preset clang also links the lesson's
# compile_commands.json to its build's, so that clangd and clang-tidy find the commands of the
# lesson by the lesson's folder. A link of an earlier build is replaced, and a link whose build is
# gone, as /tmp is after the container stops, waits for the next. A build of the lesson's own, a
# folder `cmake -B build` makes or a file, is left as it is, and the configure says so.
get_filename_component(lesson_builds "${CMAKE_BINARY_DIR}" DIRECTORY)
file(GLOB_RECURSE caches LIST_DIRECTORIES false "/tmp/compilers-build/*/CMakeCache.txt")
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
if(COMPILERS_LESSON_LINK_COMMANDS)
    file(CREATE_LINK "${CMAKE_BINARY_DIR}/compile_commands.json" "${CMAKE_SOURCE_DIR}/compile_commands.json" SYMBOLIC)
endif()

# lesson_link_llvm(<target> [COMPONENTS <component>...]) links a target of C++ to LLVM's libraries
# of the components named, core and native when none is, by what llvm-config says of them: LLVM's
# headers as the system's, so that their warnings are not the lesson's, its definitions, its static
# libraries and the system's libraries they need. The target is built with no RTTI, as LLVM is, so
# that a class of the lesson's derived from one of LLVM's links; UndefinedBehaviorSanitizer then
# leaves out its check of a dynamic type, which needs RTTI. `llvm-config --components` lists the
# components.
function(lesson_link_llvm target)
    cmake_parse_arguments(PARSE_ARGV 1 arg "" "" "COMPONENTS")
    if(arg_UNPARSED_ARGUMENTS)
        message(FATAL_ERROR "lesson_link_llvm(${target}) does not take ${arg_UNPARSED_ARGUMENTS}: it takes a target and COMPONENTS.")
    endif()
    if(NOT arg_COMPONENTS)
        set(arg_COMPONENTS core native)
    endif()
    foreach(query IN ITEMS includedir cppflags libfiles system-libs)
        set(query_args "--${query}")
        if(query STREQUAL "libfiles")
            list(APPEND query_args ${arg_COMPONENTS})
        endif()
        execute_process(COMMAND llvm-config ${query_args}
            OUTPUT_VARIABLE answer ERROR_VARIABLE error RESULT_VARIABLE result OUTPUT_STRIP_TRAILING_WHITESPACE)
        if(NOT result EQUAL 0)
            message(FATAL_ERROR "llvm-config ${query_args} failed: ${error}")
        endif()
        separate_arguments(answer UNIX_COMMAND "${answer}")
        string(MAKE_C_IDENTIFIER "${query}" key)
        set("llvm_${key}" ${answer})
    endforeach()
    list(FILTER llvm_cppflags INCLUDE REGEX "^-D")
    list(TRANSFORM llvm_cppflags REPLACE "^-D" "")
    target_include_directories(${target} SYSTEM PRIVATE ${llvm_includedir})
    target_compile_definitions(${target} PRIVATE ${llvm_cppflags})
    target_compile_options(${target} PRIVATE $<$<COMPILE_LANGUAGE:CXX>:-fno-rtti>)
    target_link_libraries(${target} PRIVATE ${llvm_libfiles} ${llvm_system_libs})
endfunction()

# lesson_add_programs(<compiler> EXTENSION <ext> [DIRECTORY <dir>] [OUTPUT s|ssa|ll|o|c] [NAME <name>]
#                     [RUNTIME <file>...] [COMPILER_ARGS <arg>...] [LINK_OPTIONS <option>...])
# adds a test of CTest, named <compiler>/<name>, or by NAME in place of the compiler where one
# compiler compiles the same programs twice, of two kinds or with two sets of arguments, for each program <dir>/<name>.<ext> of the
# lesson's language, tests/ when no directory is named, found again at each build, so that a
# program added is a test the next workflow runs. program.cmake runs it in the lesson's folder: the
# compiler, a target of the lesson, compiles it as `<compiler> <arg>... <dir>/<name>.<ext> -o
# <file>`, the file of the kind OUTPUT names — the machine's assembly, s, by default; QBE's
# language, ssa; LLVM's IR as text, ll; an object, o; or C, c —; then qbe, clang or cc makes it a
# program, linked by cc with the RUNTIME's files, of C or of assembly, of the lesson's folder; and
# the program runs, its standard input <dir>/<name>.input where it is. The test passes when the
# program writes <dir>/<name>.expected to its standard output, exactly, or nothing where there is
# no such file, and exits with the number <dir>/<name>.status holds, or 0; or, where
# <dir>/<name>.error is, when the compiler rejects the program, exiting other than 0, and its
# standard error holds each line of that file. What the compiler wrote, the program's output and
# its status are in the test's output, which `ctest -V` shows; the program stays, in
# build/<preset>/programs/<compiler>/<name>/, NAME in place of the compiler where it is given.
function(lesson_add_programs compiler)
    cmake_parse_arguments(PARSE_ARGV 1 arg "" "DIRECTORY;EXTENSION;OUTPUT;NAME" "RUNTIME;COMPILER_ARGS;LINK_OPTIONS")
    if(arg_UNPARSED_ARGUMENTS)
        message(FATAL_ERROR "lesson_add_programs(${compiler}) does not take ${arg_UNPARSED_ARGUMENTS}.")
    endif()
    if(NOT TARGET ${compiler})
        message(FATAL_ERROR "lesson_add_programs: ${compiler} is no target of the lesson: add_executable(${compiler} ...) comes first.")
    endif()
    if(NOT arg_EXTENSION)
        message(FATAL_ERROR "lesson_add_programs(${compiler}) names no EXTENSION, of the files of the programs it compiles.")
    endif()
    if(NOT arg_DIRECTORY)
        set(arg_DIRECTORY tests)
    endif()
    if(NOT arg_OUTPUT)
        set(arg_OUTPUT s)
    endif()
    if(NOT arg_NAME)
        set(arg_NAME "${compiler}")
    endif()
    set(kinds s ssa ll o c)
    if(NOT arg_OUTPUT IN_LIST kinds)
        message(FATAL_ERROR "lesson_add_programs(${compiler}): OUTPUT is ${arg_OUTPUT}, not s, ssa, ll, o or c.")
    endif()
    set(runtime "")
    foreach(file IN LISTS arg_RUNTIME)
        cmake_path(ABSOLUTE_PATH file BASE_DIRECTORY "${CMAKE_CURRENT_SOURCE_DIR}" OUTPUT_VARIABLE file)
        list(APPEND runtime "${file}")
    endforeach()
    file(GLOB programs CONFIGURE_DEPENDS RELATIVE "${CMAKE_CURRENT_SOURCE_DIR}"
        "${CMAKE_CURRENT_SOURCE_DIR}/${arg_DIRECTORY}/*.${arg_EXTENSION}")
    if(NOT programs)
        message(WARNING "lesson_add_programs(${compiler}) finds no program ${arg_DIRECTORY}/*.${arg_EXTENSION}.")
    endif()
    foreach(program IN LISTS programs)
        cmake_path(GET program STEM LAST_ONLY name)
        set(work "${CMAKE_BINARY_DIR}/programs/${arg_NAME}/${name}")
        file(GENERATE OUTPUT "${work}.cmake" CONTENT
"set(COMPILER [==[$<TARGET_FILE:${compiler}>]==])
set(COMPILER_ARGS [==[${arg_COMPILER_ARGS}]==])
set(SOURCE [==[${program}]==])
set(OUTPUT [==[${arg_OUTPUT}]==])
set(RUNTIME [==[${runtime}]==])
set(LINK_OPTIONS [==[${arg_LINK_OPTIONS}]==])
set(WORK [==[${work}]==])
")
        add_test(NAME "${arg_NAME}/${name}"
            COMMAND "${CMAKE_COMMAND}" -D "CONFIG=${work}.cmake" -P /usr/local/share/compilers-lesson/program.cmake
            WORKING_DIRECTORY "${CMAKE_CURRENT_SOURCE_DIR}")
        set_tests_properties("${arg_NAME}/${name}" PROPERTIES TIMEOUT 60 LABELS program)
    endforeach()
endfunction()
