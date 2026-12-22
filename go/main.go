package main

import (
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"time"
)

func number(s string, lo, hi int) int {
	v, err := strconv.Atoi(s)
	if err != nil || v < lo || v > hi {
		log.Fatal("Проверьте диапазон параметров")
	}
	return v
}
func benchmark(n, steps int) {
	fmt.Println("Примитив     Медиана (мс)")
	for mode, name := range modes {
		var times [11]float64
		for i := range times {
			start := time.Now()
			race(n, steps, mode)
			times[i] = float64(time.Since(start).Nanoseconds()) / 1e6
		}
		sort.Float64s(times[:])
		fmt.Printf("%-13s%.3f\n", name, times[5])
	}
}
func main() {
	log.SetFlags(0)
	args := os.Args[1:]
	const usage = "1 [потоки шаги [режим]] | 1.1 [потоки шаги] | generate N T seed | 2 | 3 [философы раунды]"
	if len(args) == 0 {
		log.Fatal(usage)
	}
	task := args[0]
	if task == "generate" && len(args) == 4 {
		generate(number(args[1], 0, 1000000), number(args[2], 1, 128), uint32(number(args[3], 0, 2147483647)))
		return
	}
	if task == "2" && len(args) == 1 {
		if err := recruits(); err != nil {
			log.Fatal(err)
		}
		return
	}
	if len(args) != 1 && len(args) != 3 && !(len(args) == 4 && task == "1") {
		log.Fatal(usage)
	}
	n, steps, lo, hi := 4, 32, 1, 100000
	switch task {
	case "3":
		n, steps, lo, hi = 5, 3, 2, 1000
	case "1.1":
		steps = 1000
	case "1":
	default:
		log.Fatal(usage)
	}
	if len(args) >= 3 {
		n = number(args[1], lo, 128)
		steps = number(args[2], 1, hi)
	}
	switch task {
	case "1":
		mode := 0
		if len(args) == 4 {
			mode = number(args[3], 1, 6) - 1
		}
		r := race(n, steps, mode)
		fmt.Println(modes[mode])
		for i, id := range r.finish {
			fmt.Printf("%d. Поток %d |%s|\n", i+1, id+1, r.tracks[id])
		}
	case "1.1":
		benchmark(n, steps)
	case "3":
		meals, peak := philosophers(n, steps)
		for i, x := range meals {
			fmt.Printf("Философ %d: %d\n", i+1, x)
		}
		fmt.Println("Максимум за столом:", peak)
	}
}
