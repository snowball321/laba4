package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

type opinion struct{ doctor, category string }
type recruit struct {
	name, birth string
	opinions    []opinion
}

func fit(r recruit) bool {
	for _, o := range r.opinions {
		if o.category != "А" && o.category != "Б" {
			return false
		}
	}
	return len(r.opinions) > 0
}
func readRecruit(in io.Reader) (recruit, error) {
	var r recruit
	var k int
	_, err := fmt.Fscanf(in, "%q %s %d", &r.name, &r.birth, &k)
	if err != nil || r.name == "" || k < 0 || k > 100 {
		return r, fmt.Errorf("ошибка записи")
	}
	d, e := time.Parse("2006-01-02", r.birth)
	if e != nil || d.Year() == 0 {
		return r, fmt.Errorf("ошибка даты")
	}
	for i := 0; i < k; i++ {
		var o opinion
		if _, e := fmt.Fscanf(in, " %q %s", &o.doctor, &o.category); e != nil || o.doctor == "" {
			return r, fmt.Errorf("ошибка заключения")
		}
		switch o.category {
		case "А", "Б", "В", "Г", "Д":
		default:
			return r, fmt.Errorf("ошибка категории")
		}
		r.opinions = append(r.opinions, o)
	}
	return r, nil
}
func process(data []recruit, threads int, out []byte) {
	n := len(data)
	if n < threads {
		threads = n
	}
	var wg sync.WaitGroup
	wg.Add(threads)
	for t := 0; t < threads; t++ {
		go func(id int) {
			defer wg.Done()
			for i := id * n / threads; i < (id+1)*n/threads; i++ {
				if fit(data[i]) {
					out[i] = 1
				}
			}
		}(t)
	}
	wg.Wait()
}
func recruits() error {
	in := bufio.NewReader(os.Stdin)
	var n, threads int
	if _, err := fmt.Fscanln(in, &n, &threads); err != nil || n < 0 || n > 1000000 || threads < 1 || threads > 128 {
		return fmt.Errorf("ошибка размера или числа потоков")
	}
	data := make([]recruit, n)
	for i := range data {
		line, err := in.ReadString('\n')
		if err != nil && err != io.EOF {
			return err
		}
		r, err := readRecruit(bufio.NewReaderSize(bytes.NewBufferString(line), 256))
		if err != nil {
			return fmt.Errorf("запись %d: %w", i+1, err)
		}
		data[i] = r
	}
	seq, par := make([]byte, n), make([]byte, n)
	start := time.Now()
	for i, r := range data {
		if fit(r) {
			seq[i] = 1
		}
	}
	middle := time.Now()
	process(data, threads, par)
	end := time.Now()
	if !bytes.Equal(seq, par) {
		return fmt.Errorf("результаты различаются")
	}
	fmt.Printf("Последовательно (мкс): %.3f\nПараллельно (мкс): %.3f\nГодны: %d\n", float64(middle.Sub(start).Nanoseconds())/1000, float64(end.Sub(middle).Nanoseconds())/1000, bytes.Count(par, []byte{1}))
	for i, r := range data {
		if par[i] != 0 {
			fmt.Println(r.name, r.birth)
		}
	}
	return nil
}
