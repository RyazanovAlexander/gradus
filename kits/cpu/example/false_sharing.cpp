// Two threads counting 100 million times each, in the layout its argument names, adjacent or
// aligned, for perf to count the cycles and the misses of the cache it takes:
// perf stat --event=cycles:u,instructions:u,cache-misses:u ./build/release/false_sharing adjacent
#include <cstdint>
#include <print>
#include <string_view>

#include "counters.hpp"

namespace {

template <typename Counters> int run() {
  Counters counters;
  count(counters, 100'000'000);
  std::println("{} {}", counters.first.load(), counters.second.load());
  return 0;
}

} // namespace

int main(int argc, char *argv[]) {
  const std::string_view layout = argc == 2 ? argv[1] : "";
  if (layout == "adjacent") {
    return run<Adjacent>();
  }
  if (layout == "aligned") {
    return run<Aligned>();
  }
  std::println(stderr, "usage: false_sharing adjacent|aligned");
  return 2;
}
