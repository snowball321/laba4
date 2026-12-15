package main

import (
	"runtime"
	"sync"
	"time"
)

// Официант выдаёт пару вилок по номеру заявки.
type table struct {
	changed                     *sync.Cond
	used                        []bool
	next, serving, active, peak int
}

func (t *table) take(i int) {
	t.changed.L.Lock()
	defer t.changed.L.Unlock()
	ticket, j := t.next, (i+1)%len(t.used)
	t.next++
	for ticket != t.serving || t.used[i] || t.used[j] {
		t.changed.Wait()
	}
	t.used[i], t.used[j] = true, true
	t.serving++
	t.active++
	if t.active > t.peak {
		t.peak = t.active
	}
	t.changed.Broadcast()
}
func (t *table) release(i int) {
	t.changed.L.Lock()
	defer t.changed.L.Unlock()
	t.used[i], t.used[(i+1)%len(t.used)] = false, false
	t.active--
	t.changed.Broadcast()
}
func philosophers(n, rounds int) ([]int, int) {
	t := table{changed: sync.NewCond(&sync.Mutex{}), used: make([]bool, n)}
	meals := make([]int, n)
	var wg sync.WaitGroup
	wg.Add(n)
	for i := range meals {
		go func(id int) {
			defer wg.Done()
			for r := 0; r < rounds; r++ {
				runtime.Gosched()
				t.take(id)
				time.Sleep(time.Millisecond)
				meals[id]++
				t.release(id)
			}
		}(i)
	}
	wg.Wait()
	return meals, t.peak
}
