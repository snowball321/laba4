#include "tasks.h"
#include <chrono>
#include <cstdint>
#include <iomanip>
#include <iostream>

namespace lab {
void generate(int n, int threads, unsigned seed) {
  using namespace std::chrono;
  std::uint32_t state = seed;
  auto pick = [&](int limit) {
    state = state * 1664525u + 1013904223u;
    return int((state >> 8) % limit);
  };
  const char *last[] = {"Орлов", "Зайцев", "Волков", "Соколов"};
  const char *first[] = {"Иван", "Олег", "Михаил", "Павел"};
  const char *middle[] = {"Игоревич", "Петрович", "Олегович", "Иванович"};
  const char *doctors[] = {"Хирург", "Терапевт", "Невролог"};
  const char *grades[] = {"А", "Б", "В", "Г", "Д"};
  std::cout << n << ' ' << threads << '\n';
  for (int i = 0; i < n; ++i) {
    std::cout << '"' << last[pick(4)] << ' ' << first[pick(4)]
              << ' ' << middle[pick(4)] << "\" ";
    auto date = year_month_day(sys_days{year{2000}/1/1} + days{pick(2557)});
    int k = pick(4);
    std::cout << int(date.year()) << '-' << std::setfill('0')
              << std::setw(2) << unsigned(date.month()) << '-'
              << std::setw(2) << unsigned(date.day()) << ' ' << k;
    for (int j = 0; j < k; ++j)
      std::cout << ' ' << std::quoted(doctors[j]) << ' ' << grades[pick(5)];
    std::cout << '\n';
  }
}
} // namespace lab
