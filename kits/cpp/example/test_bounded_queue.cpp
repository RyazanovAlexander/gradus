#include <gtest/gtest.h>

import std;
import bounded_queue;

TEST(BoundedQueue, PopsInTheOrderPushed) {
  BoundedQueue<std::string> queue{3};
  queue.push("a");
  queue.push("b");
  EXPECT_EQ(queue.size(), 2);
  EXPECT_EQ(queue.pop(), "a");
  EXPECT_EQ(queue.pop(), "b");
}

TEST(BoundedQueue, TryPopOfAnEmptyQueueGivesNothing) {
  BoundedQueue<int> queue{1};
  EXPECT_EQ(queue.try_pop(), std::nullopt);
}

TEST(BoundedQueue, AProducerFillsItFasterThanItEmpties) {
  BoundedQueue<int> queue{2};
  std::jthread producer{[&queue] {
    for (int i = 1; i <= 1000; ++i) {
      queue.push(i);
    }
  }};
  long sum = 0;
  for (int i = 0; i < 1000; ++i) {
    sum += queue.pop();
  }
  EXPECT_EQ(sum, 500500);
  EXPECT_LE(queue.size(), 2);
}
