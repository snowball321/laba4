#include "tasks.h"
#include <algorithm>
#include <chrono>
#include <condition_variable>
#include <iostream>
#include <mutex>
#include <thread>
namespace lab {
namespace {
// Официант выдаёт обе вилки сразу, в порядке поступления заявок.
class Table {
  std::mutex guard;
  std::condition_variable changed;
  std::vector<bool> used;
  int next = 0, serving = 0, active = 0;

public:
  int peak = 0;
  explicit Table(int n) : used(n) {}
  void take(int i) {
    std::unique_lock lock(guard);
    int ticket = next++, j = (i + 1) % used.size();
    changed.wait(lock,
                 [&] { return ticket == serving && !used[i] && !used[j]; });
    used[i] = used[j] = true;
    serving++;
    peak = std::max(peak, ++active);
    changed.notify_all();
  }
  void release(int i) {
    std::lock_guard lock(guard);
    used[i] = used[(i + 1) % used.size()] = false;
    --active;
    changed.notify_all();
  }
};
} // namespace
void philosophers(int n, int rounds) {
  Table table(n);
  std::vector<int> meals(n);
  {
    std::vector<std::jthread> workers;
    for (int i = 0; i < n; ++i)
      workers.emplace_back([&, i] {
        for (int r = 0; r < rounds; ++r) {
          std::this_thread::yield();
          table.take(i);
          std::this_thread::sleep_for(std::chrono::milliseconds(1));
          ++meals[i];
          table.release(i);
        }
      });
  }
  for (int i = 0; i < n; ++i)
    std::cout << "Философ " << i + 1 << ": " << meals[i] << "\n";
  std::cout << "Максимум за столом: " << table.peak << "\n";
}
} // namespace lab
