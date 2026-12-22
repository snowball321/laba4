#pragma once
#include <string>
#include <vector>
namespace lab {
inline const std::vector<std::string> modes = {
    "Mutex", "Semaphore", "Barrier", "SpinLock", "SpinWait", "Monitor"};
struct Result {
  std::vector<std::string> tracks;
  std::vector<int> finish;
};
Result race(int n, int steps, int mode);
void recruits();
void generate(int n, int threads, unsigned seed);
void philosophers(int n, int rounds);
} // namespace lab
