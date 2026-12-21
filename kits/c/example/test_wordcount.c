#include <unity.h>

#include "wordcount.h"

void setUp(void) {}

void tearDown(void) {}

static void test_an_empty_string_has_no_words(void) {
  TEST_ASSERT_EQUAL_size_t(0, count_words(""));
}

static void test_a_null_pointer_has_no_words(void) {
  TEST_ASSERT_EQUAL_size_t(0, count_words(nullptr));
}

static void test_words_are_split_by_any_space(void) {
  TEST_ASSERT_EQUAL_size_t(3, count_words("one two\tthree"));
  TEST_ASSERT_EQUAL_size_t(2, count_words("  one \n\n two  "));
}

int main(void) {
  UNITY_BEGIN();
  RUN_TEST(test_an_empty_string_has_no_words);
  RUN_TEST(test_a_null_pointer_has_no_words);
  RUN_TEST(test_words_are_split_by_any_space);
  return UNITY_END();
}
