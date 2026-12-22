#include "tasks.h"
#include <atomic>
#include <barrier>
#include <chrono>
#include <condition_variable>
#include <mutex>
#include <random>
#include <semaphore>
#include <stdexcept>
#include <thread>
namespace lab {
namespace {
// Монитор передаёт право на вход одному ожидающему потоку.
class Monitor {
  std::mutex guard;
  std::condition_variable ready;
  bool busy = false;

public:
  void lock() {
    std::unique_lock lock(guard);
    ready.wait(lock, [&] { return !busy; });
    busy = true;
  }
  void unlock() {
    {
      std::lock_guard lock(guard);
      busy = false;
    }
    ready.notify_one();
  }
};
class SpinLock {
  std::atomic_flag held = ATOMIC_FLAG_INIT;

public:
  void lock() {
    while (held.test_and_set(std::memory_order_acquire)) {}
  }
  void unlock() { held.clear(std::memory_order_release); }
};

// Счётчик ожидания принадлежит одной попытке входа.
class SpinWait {
  std::atomic_flag held = ATOMIC_FLAG_INIT;

public:
  void lock() {
    unsigned failures = 0;
    while (held.test_and_set(std::memory_order_acquire)) {
      if (failures < 64) ++failures;
      if (failures == 64)
        std::this_thread::sleep_for(std::chrono::microseconds(1));
      else if (failures > 16)
        std::this_thread::yield();
    }
  }
  void unlock() { held.clear(std::memory_order_release); }
};
} // namespace
Result race(int n, int steps, int mode) {
  if (n < 1 || n > 128 || steps < 1 || steps > 100000 || mode < 0 ||
      mode >= int(modes.size()))
    throw std::invalid_argument("race parameters");
  Result result;
  result.tracks.resize(n);
  result.finish.resize(n);
  for (auto &row : result.tracks)
    row.reserve(steps);
  std::atomic<int> place{0};
  std::mutex mutex;
  std::binary_semaphore semaphore(1);
  std::barrier phase(n);
  Monitor monitor;
  SpinLock spinLock;
  SpinWait spinWait;
  std::atomic<int> start{0};
  std::vector<std::jthread> workers;
  // Стартуем вместе. При ошибке создания потока отменяем старт всей группы.
  try {
    for (int i = 0; i < n; ++i)
      workers.emplace_back([&, i] {
        std::mt19937 rng(42 + i);
        std::uniform_int_distribution<int> ascii(33, 126);
        start.wait(0);
        if (start.load() < 0)
          return;
        for (int j = 0; j < steps; ++j) {
          char c = static_cast<char>(ascii(rng));
          auto step = [&] {
            result.tracks[i].push_back(c);
            if (j + 1 == steps)
              result.finish[place.fetch_add(1)] = i;
          };
          switch (mode) {
          case 0: {
            std::lock_guard lock(mutex);
            step();
            break;
          }
          case 1:
            semaphore.acquire();
            step();
            semaphore.release();
            break;
          // Каждый участник пишет только в свою дорожку. Барьер разделяет
          // раунды.
          case 2:
            phase.arrive_and_wait();
            step();
            break;
          case 3: {
            std::lock_guard lock(spinLock);
            step();
            break;
          }
          case 4: {
            std::lock_guard lock(spinWait);
            step();
            break;
          }
          case 5: {
            std::lock_guard lock(monitor);
            step();
            break;
          }
          }
        }
      });
  } catch (...) {
    start = -1;
    start.notify_all();
    throw;
  }
  start = 1;
  start.notify_all();
  for (auto &worker : workers)
    worker.join();
  return result;
}
} // namespace lab
// Точка входа для Stopwatch и BenchmarkDotNet.
extern "C" int run_race(int n, int steps, int mode) {
  try {
    return lab::race(n, steps, mode).finish.front();
  } catch (...) {
    return -1;
  }
}
