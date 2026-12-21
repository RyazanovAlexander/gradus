# The lesson's build. `make test` builds the tests with gcc, AddressSanitizer and
# UndefinedBehaviorSanitizer, and runs them; `make test CC=clang` does the same with clang, and
# `make test SAN=` builds them with no sanitizer, and `make test SAN=thread` with ThreadSanitizer.
# `make check` runs the tests with both compilers, with AddressSanitizer and
# UndefinedBehaviorSanitizer and then with ThreadSanitizer.
# Every target builds anew, so that a change of the compiler or of the sanitizers is never left
# behind by an older build.
CC = gcc
SAN = address,undefined
CFLAGS = -std=c23 -g -O1 -Wall -Wextra -Wpedantic -Werror
ifneq ($(SAN),)
CFLAGS += -fsanitize=$(SAN) -fno-omit-frame-pointer -fno-sanitize-recover=all
endif

.PHONY: test check

test:
	$(CC) $(CFLAGS) -o test_wordcount test_wordcount.c wordcount.c -lunity
	./test_wordcount

check:
	$(MAKE) --no-print-directory test CC=gcc
	$(MAKE) --no-print-directory test CC=clang
	$(MAKE) --no-print-directory test CC=gcc SAN=thread
	$(MAKE) --no-print-directory test CC=clang SAN=thread
