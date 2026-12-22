# A program of a lesson's tests, run by CTest as `cmake -D CONFIG=<file> -P` of this script in the
# lesson's folder, by the test lesson_add_programs added (lesson.cmake), whose file CONFIG sets
# COMPILER, the program of the lesson's compiler; COMPILER_ARGS, its arguments before the source;
# SOURCE, the program of the lesson's language, by its path in the lesson's folder; OUTPUT, the kind
# of file the compiler writes; RUNTIME, the files of C or of assembly the program links with; and
# LINK_OPTIONS, cc's; and WORK, the folder of what the test makes. The compiler compiles SOURCE,
# what it wrote is shown, the program is made of it and runs, and what it wrote and its status are
# compared with the files beside SOURCE that say what they should be. The first difference fails
# the test, saying what was expected and what came.
include("${CONFIG}")
cmake_path(GET SOURCE STEM LAST_ONLY name)
cmake_path(REMOVE_EXTENSION SOURCE LAST_ONLY OUTPUT_VARIABLE base)
file(REMOVE_RECURSE "${WORK}")
file(MAKE_DIRECTORY "${WORK}")
set(written "${WORK}/${name}.${OUTPUT}")

# The compiler and the program run with no file larger than 16 MiB, 32768 blocks of 512 bytes, so
# that a compiler or a program gone wrong, writing without end, stops there instead of filling the
# container's /tmp; their outputs go to files of WORK, not into memory.
set(bounded sh -c "ulimit -f 32768 && exec \"$0\" \"$@\"")

# What a file holds, shown under a title, cut at 16 KB, so that a compiler gone wrong does not fill
# the output; an empty file shows nothing.
function(show title path)
    file(SIZE "${path}" size)
    if(size EQUAL 0)
        return()
    endif()
    file(READ "${path}" text LIMIT 16384)
    if(size GREATER 16384)
        string(APPEND text "\n[… ${size} bytes, cut at 16 KB]")
    endif()
    message("── ${title}\n${text}")
endfunction()

# The end of a test that fails: what failed, in one line, after what shows it, printed as it is —
# CMake wraps and indents the message of an error —, and the script exits 1.
function(fail line)
    message("✗ ${line}")
    cmake_language(EXIT 1)
endfunction()

execute_process(COMMAND ${bounded} "${COMPILER}" ${COMPILER_ARGS} "${SOURCE}" -o "${written}"
    RESULT_VARIABLE status OUTPUT_FILE "${WORK}/compiler.out" ERROR_FILE "${WORK}/compiler.err" TIMEOUT 30)
show("the compiler's standard output" "${WORK}/compiler.out")
show("the compiler's standard error" "${WORK}/compiler.err")

if(EXISTS "${base}.error")
    if(status EQUAL 0)
        fail("The compiler accepted ${SOURCE}, which ${base}.error says it rejects.")
    endif()
    # Each line of the file, split by hand: a list of CMake would split a line at a ; and join lines
    # across a [.
    file(READ "${WORK}/compiler.err" err LIMIT 1048576)
    file(READ "${base}.error" lines)
    while(NOT lines STREQUAL "")
        string(FIND "${lines}" "\n" end)
        if(end EQUAL -1)
            set(line "${lines}")
            set(lines "")
        else()
            string(SUBSTRING "${lines}" 0 ${end} line)
            math(EXPR next "${end} + 1")
            string(SUBSTRING "${lines}" ${next} -1 lines)
        endif()
        string(STRIP "${line}" line)
        if(line STREQUAL "")
            continue()
        endif()
        string(FIND "${err}" "${line}" at)
        if(at EQUAL -1)
            message("── the line of ${base}.error\n${line}")
            fail("The compiler rejected ${SOURCE}, exiting ${status}, and its standard error lacks a line of ${base}.error.")
        endif()
    endwhile()
    message("The compiler rejected ${SOURCE}, exiting ${status}, as ${base}.error says.")
    return()
endif()
if(NOT status EQUAL 0)
    fail("The compiler failed on ${SOURCE}: ${status}.")
endif()
if(NOT EXISTS "${written}")
    fail("The compiler exited 0 and wrote no ${written}: it is called as `compiler ${SOURCE} -o ${written}`.")
endif()
if(NOT OUTPUT STREQUAL "o")
    show("${name}.${OUTPUT}, what the compiler wrote" "${written}")
endif()

# The program: QBE's language becomes the machine's assembly by qbe, LLVM's IR an object by clang,
# and cc links the program of it, of the runtime and of the C library.
set(input "${written}")
if(OUTPUT STREQUAL "ssa")
    set(input "${WORK}/${name}.s")
    execute_process(COMMAND qbe -o "${input}" "${written}" RESULT_VARIABLE status ERROR_FILE "${WORK}/qbe.err")
    if(NOT status EQUAL 0)
        show("qbe's standard error" "${WORK}/qbe.err")
        fail("qbe rejected ${name}.ssa: ${status}.")
    endif()
    show("${name}.s, what qbe made of it" "${input}")
elseif(OUTPUT STREQUAL "ll")
    set(input "${WORK}/${name}.o")
    execute_process(COMMAND clang -Wno-override-module -c -o "${input}" "${written}" RESULT_VARIABLE status ERROR_FILE "${WORK}/clang.err")
    if(NOT status EQUAL 0)
        show("clang's standard error" "${WORK}/clang.err")
        fail("clang rejected ${name}.ll: ${status}.")
    endif()
endif()
set(program "${WORK}/${name}")
execute_process(COMMAND cc -g ${LINK_OPTIONS} -o "${program}" "${input}" ${RUNTIME}
    RESULT_VARIABLE status OUTPUT_FILE "${WORK}/cc.out" ERROR_FILE "${WORK}/cc.out")
if(NOT status EQUAL 0)
    show("cc's output" "${WORK}/cc.out")
    fail("cc did not make the program of ${name}.${OUTPUT}: ${status}.")
endif()

# The program's standard input is its file of input, or empty, so that a program that reads it
# without one ends at once instead of waiting for CTest's.
set(stdin /dev/null)
if(EXISTS "${base}.input")
    set(stdin "${base}.input")
endif()
execute_process(COMMAND ${bounded} "${program}" INPUT_FILE "${stdin}"
    RESULT_VARIABLE status OUTPUT_FILE "${WORK}/${name}.stdout" ERROR_FILE "${WORK}/${name}.stderr" TIMEOUT 10)
show("the program's standard output" "${WORK}/${name}.stdout")
show("the program's standard error" "${WORK}/${name}.stderr")

set(expected "${base}.expected")
set(holds "what ${expected} holds")
if(NOT EXISTS "${expected}")
    set(expected "${WORK}/nothing.expected")
    set(holds "nothing, as there is no ${base}.expected")
    file(WRITE "${expected}" "")
endif()
set(expected_status 0)
if(EXISTS "${base}.status")
    file(READ "${base}.status" expected_status LIMIT 64)
    string(STRIP "${expected_status}" expected_status)
endif()
execute_process(COMMAND "${CMAKE_COMMAND}" -E compare_files "${expected}" "${WORK}/${name}.stdout"
    RESULT_VARIABLE differs OUTPUT_QUIET ERROR_QUIET)
if(NOT differs EQUAL 0)
    show("expected, ${expected}" "${expected}")
    fail("The program of ${SOURCE} wrote other than ${holds}: its standard output is above.")
endif()
if(NOT status STREQUAL expected_status)
    fail("The program of ${SOURCE} exited ${status}, not ${expected_status}.")
endif()
message("The program of ${SOURCE} wrote what is expected and exited ${status}.")
