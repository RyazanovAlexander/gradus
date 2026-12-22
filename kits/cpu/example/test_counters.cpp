#include <gtest/gtest.h>

#include <cstddef>

#include "counters.hpp"

TEST(Counters, AdjacentOnesShareALine) {
  EXPECT_EQ(alignof(Adjacent), cache_line);
  EXPECT_LE(offsetof(Adjacent, second) + sizeof(std::int64_t), cache_line);
}

TEST(Counters, AlignedOnesLieALineApart) {
  EXPECT_GE(offsetof(Aligned, second) - offsetof(Aligned, first), cache_line);
  EXPECT_EQ(alignof(Aligned), cache_line);
}

TEST(Counters, AdjacentOnesCountEveryAdd) {
  Adjacent counters;
  count(counters, 100'000);
  EXPECT_EQ(counters.first.load(), 100'000);
  EXPECT_EQ(counters.second.load(), 100'000);
}

TEST(Counters, AlignedOnesCountEveryAdd) {
  Aligned counters;
  count(counters, 100'000);
  EXPECT_EQ(counters.first.load(), 100'000);
  EXPECT_EQ(counters.second.load(), 100'000);
}
