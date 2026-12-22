package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"time"
)

func generate(n, threads int, state uint32) {
	pick := func(limit int) int {
		state = state*1664525 + 1013904223
		return int(state>>8) % limit
	}
	last := []string{"Орлов", "Зайцев", "Волков", "Соколов"}
	first := []string{"Иван", "Олег", "Михаил", "Павел"}
	middle := []string{"Игоревич", "Петрович", "Олегович", "Иванович"}
	doctors := []string{"Хирург", "Терапевт", "Невролог"}
	grades := []string{"А", "Б", "В", "Г", "Д"}
	start := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	out := bufio.NewWriter(os.Stdout)
	fmt.Fprintln(out, n, threads)
	for i := 0; i < n; i++ {
		name := last[pick(4)] + " " + first[pick(4)] + " " + middle[pick(4)]
		date := start.AddDate(0, 0, pick(2557))
		k := pick(4)
		fmt.Fprintf(out, "%q %s %d", name, date.Format("2006-01-02"), k)
		for j := 0; j < k; j++ {
			fmt.Fprintf(out, " %q %s", doctors[j], grades[pick(5)])
		}
		fmt.Fprintln(out)
	}
	if err := out.Flush(); err != nil {
		log.Fatal(err)
	}
}
