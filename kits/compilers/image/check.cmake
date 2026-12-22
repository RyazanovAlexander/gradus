# The check of a lesson of the compilers kit, `cmake -P` of it in the lesson's folder: the workflows
# of the kit's presets one after another — clang, then gcc, both with AddressSanitizer and
# UndefinedBehaviorSanitizer —, each its configure, build and tests, the programs the lesson's
# compiler compiles among them; the first that fails stops the check, and cmake exits 1.
foreach(preset IN ITEMS clang gcc)
    message(STATUS "The workflow ${preset}")
    execute_process(COMMAND "${CMAKE_COMMAND}" --workflow --preset=${preset} RESULT_VARIABLE result)
    if(NOT result EQUAL 0)
        message(FATAL_ERROR "The workflow ${preset} failed: ${result}")
    endif()
endforeach()
