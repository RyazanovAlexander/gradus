// The runtime of a program of calc: what its main calls, written in C and linked with it.
#include <inttypes.h>
#include <stdint.h>
#include <stdio.h>

void print_i64(int64_t value);

// Prints a value of a line, and a new line after it.
void print_i64(int64_t value) { printf("%" PRId64 "\n", value); }
