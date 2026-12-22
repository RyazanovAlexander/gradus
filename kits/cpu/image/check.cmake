# The check of a lesson of the kit of the hardware's concurrency, `cmake -P` of it in the lesson's
# folder: the workflows of the kit's presets one after another — clang, with AddressSanitizer and
# UndefinedBehaviorSanitizer, then clang-tsan and gcc-tsan, with ThreadSanitizer, then release,
# GCC's -O2, the build a lesson measures —, each its configure, build and tests; the first that
# fails stops the check, and cmake exits 1.
foreach(preset IN ITEMS clang clang-tsan gcc-tsan release)
    message(STATUS "The workflow ${preset}")
    execute_process(COMMAND "${CMAKE_COMMAND}" --workflow --preset=${preset} RESULT_VARIABLE result)
    if(NOT result EQUAL 0)
        message(FATAL_ERROR "The workflow ${preset} failed: ${result}")
    endif()
endforeach()
