#include "wordcount.h"

#include <ctype.h>

size_t count_words(const char *text) {
  if (text == nullptr) {
    return 0;
  }
  size_t words = 0;
  bool inside = false;
  for (const char *p = text; *p != '\0'; p++) {
    bool space = isspace((unsigned char)*p) != 0;
    if (!space && !inside) {
      words++;
    }
    inside = !space;
  }
  return words;
}
