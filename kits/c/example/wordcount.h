#ifndef WORDCOUNT_H
#define WORDCOUNT_H

#include <stddef.h>

// count_words counts the words of a string: runs of characters other than
// spaces, tabs and new lines. A null pointer has none.
size_t count_words(const char *text);

#endif
