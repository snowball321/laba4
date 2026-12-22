#!/bin/sh
set -eu
for exe in ./build/lab-cpp ./build/lab-go; do
  for mode in 1 2 3 4 5 6; do
    timeout 15 "$exe" 1 7 100 "$mode" > build/finish.txt
    awk 'NR>1 { if ($1 != (NR-1)"." || $3<1 || $3>7 || seen[$3]++) exit 1
      sub(/^[^|]*[|]/,""); if(length($0)!=101) exit 1 }
      END {if(NR!=8) exit 1}' build/finish.txt
  done
  "$exe" 2 < examples/recruits.txt > build/answer.txt
  tail -n +3 build/answer.txt | diff - tests/expected.txt
  echo '0 4' | "$exe" 2 | grep -q '^Годны: 0$'
  if printf '1 1\n"Тест" 2001-02-29 0\n' | "$exe" 2 2>/dev/null; then exit 1; fi
  if "$exe" 1 0 10 2>/dev/null; then exit 1; fi
  for n in 2 5 8; do
    timeout 10 "$exe" 3 "$n" 5 > build/meals.txt
    awk -v n="$n" 'NR<=n && $NF!=5 {exit 1}
      END {if(NR!=n+1 || $NF<1 || $NF>int(n/2)) exit 1}' build/meals.txt
  done
  echo "$exe OK"
done

# Одинаковые параметры должны давать один файл и один список прошедших.
for lang in cpp go; do
  exe="./build/lab-$lang"
  "$exe" generate 1000 4 20 > "build/$lang.txt"
  test "$(wc -l < "build/$lang.txt")" -eq 1001
  "$exe" 2 < "build/$lang.txt" > "build/$lang.out"
  tail -n +3 "build/$lang.out" > "build/$lang.fit"
  "$exe" generate 0 1 0 | "$exe" 2 | grep -q '^Годны: 0$'
  if "$exe" generate 1 0 20 2>/dev/null; then exit 1; fi
  for mode in 4 5; do
    "$exe" 1 4 32 "$mode" > build/spin.txt
    if [ "$mode" = 4 ]; then name=SpinLock; else name=SpinWait; fi
    grep -qx "$name" build/spin.txt
  done
done
cmp build/cpp.txt build/go.txt
cmp build/cpp.fit build/go.fit
grep -qx "Годны: 141" build/cpp.fit
./build/lab-cpp generate 10 4 20 | cmp - examples/generated.txt
echo "SpinLock, SpinWait, generate OK"
