# The check of a lesson of the C++ kit, `cmake -P` of it in the lesson's folder: the workflows of the
# kit's presets one after another — clang and gcc, each with AddressSanitizer and
# UndefinedBehaviorSanitizer, then clang-tsan and gcc-tsan, with ThreadSanitizer —, each its
# configure, build and tests; the first that fails stops the check, and cmake exits 1.
foreach(preset IN ITEMS clang gcc clang-tsan gcc-tsan)
    message(STATUS "The workflow ${preset}")
    execute_process(COMMAND "${CMAKE_COMMAND}" --workflow --preset=${preset} RESULT_VARIABLE result)
    if(NOT result EQUAL 0)
        message(FATAL_ERROR "The workflow ${preset} failed: ${result}")
    endif()
endforeach()
