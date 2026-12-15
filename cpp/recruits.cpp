#include "tasks.h"
#include <algorithm>
#include <chrono>
#include <iomanip>
#include <iostream>
#include <sstream>
#include <stdexcept>
#include <thread>
namespace lab {
namespace {
struct Opinion {
  std::string doctor, category;
};
struct Recruit {
  std::string name, birth;
  std::vector<Opinion> opinions;
};
void require(bool ok) {
  if (!ok)
    throw std::invalid_argument("Ошибка входных данных");
}
bool validDate(const std::string &s) {
  if (s.size() != 10 || s[4] != '-' || s[7] != '-')
    return false;
  for (int i = 0; i < 10; i++)
    if (i != 4 && i != 7 && (s[i] < '0' || s[i] > '9'))
      return false;
  int y = std::stoi(s.substr(0, 4)), m = std::stoi(s.substr(5, 2)),
      d = std::stoi(s.substr(8));
  using namespace std::chrono;
  return y > 0 && (year(y) / m / d).ok();
}
Recruit readRecruit() {
  Recruit r;
  int k;
  require(bool(std::cin >> std::quoted(r.name) >> r.birth >> k) &&
          !r.name.empty() && validDate(r.birth) && k >= 0 && k <= 100);
  for (int i = 0; i < k; ++i) {
    Opinion o;
    require(bool(std::cin >> std::quoted(o.doctor) >> o.category) &&
            !o.doctor.empty());
    auto &c = o.category;
    require(c == "А" || c == "Б" || c == "В" || c == "Г" || c == "Д");
    r.opinions.push_back(o);
  }
  return r;
}
bool fit(const Recruit &r) {
  return !r.opinions.empty() &&
         std::all_of(r.opinions.begin(), r.opinions.end(),
                     [](const Opinion &o) {
                       return o.category == "А" || o.category == "Б";
                     });
}
} // namespace
void recruits() {
  int n, threads;
  require(bool(std::cin >> n >> threads) && n >= 0 && n <= 1000000 &&
          threads >= 1 && threads <= 128);
  std::vector<Recruit> data;
  for (int i = 0; i < n; ++i)
    data.push_back(readRecruit());
  threads = std::min(threads, n);
  // Отдельный байт на запись исключает совместную запись в один битовый блок.
  std::vector<unsigned char> sequential(n), parallel(n);
  using Clock = std::chrono::steady_clock;
  auto begin = Clock::now();
  for (int i = 0; i < n; ++i)
    sequential[i] = fit(data[i]);
  auto middle = Clock::now();
  {
    std::vector<std::jthread> workers;
    for (int t = 0; t < threads; ++t)
      workers.emplace_back([&, t] {
        for (int i = t * n / threads; i < (t + 1) * n / threads; ++i)
          parallel[i] = fit(data[i]);
      });
  }
  auto end = Clock::now();
  if (sequential != parallel)
    throw std::logic_error("Результаты различаются");
  using Us = std::chrono::duration<double, std::micro>;
  std::cout << "Последовательно (мкс): " << Us(middle - begin).count()
            << "\nПараллельно (мкс): " << Us(end - middle).count()
            << "\nГодны: " << std::count(parallel.begin(), parallel.end(), 1)
            << "\n";
  for (int i = 0; i < n; ++i)
    if (parallel[i])
      std::cout << data[i].name << " " << data[i].birth << "\n";
}
} // namespace lab
