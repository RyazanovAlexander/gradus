// Two counters, each of its own thread: side by side, in one line of the cache, and each aligned to
// a line of its own.
#pragma once

#include <atomic>
#include <cstddef>
#include <cstdint>
#include <thread>

// The line of the cache of x86-64 and of most cores of arm64, which
// /sys/devices/system/cpu/cpu0/cache/index0/coherency_line_size says.
inline constexpr std::size_t cache_line = 64;

// Aligned to a line itself, so that its two counters share one wherever it lies.
struct alignas(cache_line) Adjacent {
  std::atomic<std::int64_t> first{0};
  std::atomic<std::int64_t> second{0};
};

struct Aligned {
  alignas(cache_line) std::atomic<std::int64_t> first{0};
  alignas(cache_line) std::atomic<std::int64_t> second{0};
};

// Two threads add one, times times, each to its own counter: no thread reads the other's, so the
// order is relaxed.
template <typename Counters> void count(Counters &counters, std::int64_t times) {
  std::jthread first{[&counters, times] {
    for (std::int64_t i = 0; i < times; ++i) {
      counters.first.fetch_add(1, std::memory_order_relaxed);
    }
  }};
  std::jthread second{[&counters, times] {
    for (std::int64_t i = 0; i < times; ++i) {
      counters.second.fetch_add(1, std::memory_order_relaxed);
    }
  }};
}
