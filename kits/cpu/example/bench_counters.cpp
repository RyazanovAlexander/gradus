// The time of two threads counting, side by side and a line apart, as Google Benchmark measures it:
// five repetitions of each, their mean, median and spread.
#include <benchmark/benchmark.h>

#include "counters.hpp"

template <typename Counters> void Count(benchmark::State &state) {
  for (auto _ : state) {
    Counters counters;
    count(counters, 10'000'000);
    benchmark::DoNotOptimize(counters.first.load());
  }
}

BENCHMARK_TEMPLATE(Count, Adjacent)->Unit(benchmark::kMillisecond)->UseRealTime()->Repetitions(5)->ReportAggregatesOnly(true);
BENCHMARK_TEMPLATE(Count, Aligned)->Unit(benchmark::kMillisecond)->UseRealTime()->Repetitions(5)->ReportAggregatesOnly(true);
