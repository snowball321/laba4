#include "tasks.h"
#include <algorithm>
#include <charconv>
#include <chrono>
#include <iomanip>
#include <iostream>
#include <stdexcept>
namespace {
int number(const char *s, int lo, int hi) {
  int v;
  auto end = s + std::char_traits<char>::length(s);
  auto r = std::from_chars(s, end, v);
  if (r.ec != std::errc{} || r.ptr != end || v < lo || v > hi)
    throw std::invalid_argument("Проверьте диапазон параметров");
  return v;
}
void benchmark(int n, int steps) {
  std::cout << "Примитив     Медиана (мс)\n";
  for (int m = 0; m < int(lab::modes.size()); ++m) {
    std::vector<double> times;
    for (int k = 0; k < 11; ++k) {
      auto start = std::chrono::steady_clock::now();
      auto result = lab::race(n, steps, m);
      auto end = std::chrono::steady_clock::now();
      times.push_back(
          std::chrono::duration<double, std::milli>(end - start).count());
    }
    std::sort(times.begin(), times.end());
    std::cout << std::left << std::setw(13) << lab::modes[m] << std::fixed
              << std::setprecision(3) << times[5] << "\n";
  }
}
} // namespace
int main(int argc, char **argv) try {
  std::string task = argc > 1 ? argv[1] : "";
  if (task == "generate" && argc == 5) {
    lab::generate(number(argv[2], 0, 1000000), number(argv[3], 1, 128),
                  number(argv[4], 0, 2147483647));
    return 0;
  }
  if (task == "2" && argc == 2) {
    lab::recruits();
    return 0;
  }
  if ((task == "1" || task == "1.1" || task == "3") &&
      (argc == 2 || argc == 4 || (argc == 5 && task == "1"))) {
    int n = argc >= 4 ? number(argv[2], task == "3" ? 2 : 1, 128)
                      : (task == "3" ? 5 : 4);
    int steps = argc >= 4 ? number(argv[3], 1, task == "3" ? 1000 : 100000)
                          : (task == "3"   ? 3
                             : task == "1" ? 32
                                           : 1000);
    if (task == "3")
      lab::philosophers(n, steps);
    else if (task == "1.1")
      benchmark(n, steps);
    else {
      int mode = argc == 5 ? number(argv[4], 1, 6) - 1 : 0;
      auto r = lab::race(n, steps, mode);
      std::cout << lab::modes[mode] << "\n";
      for (int i = 0; i < n; ++i) {
        int id = r.finish[i];
        std::cout << i + 1 << ". Поток " << id + 1 << " |" << r.tracks[id]
                  << "|\n";
      }
    }
    return 0;
  }
  std::cerr << "1 [потоки шаги [режим]] | 1.1 [потоки шаги] | generate N T seed | 2 | 3 [философы "
               "раунды]\n";
  return 1;
} catch (const std::exception &e) {
  std::cerr << e.what() << "\n";
  return 1;
}
