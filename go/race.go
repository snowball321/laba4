package main

import (
	"math/rand"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

var modes = []string{"Mutex", "Semaphore", "Barrier", "SpinLock", "SpinWait", "Monitor"}

type result struct {
	tracks [][]byte
	finish []int
}

// Номер поколения защищает от смешивания соседних раундов.
type barrier struct {
	cond                     *sync.Cond
	count, generation, total int
}

func (b *barrier) wait() {
	b.cond.L.Lock()
	g := b.generation
	b.count++
	if b.count == b.total {
		b.count = 0
		b.generation++
		b.cond.Broadcast()
	} else {
		for g == b.generation {
			b.cond.Wait()
		}
	}
	b.cond.L.Unlock()
}

type monitor struct {
	cond *sync.Cond
	busy bool
}

func (m *monitor) lock() {
	m.cond.L.Lock()
	for m.busy {
		m.cond.Wait()
	}
	m.busy = true
	m.cond.L.Unlock()
}
func (m *monitor) unlock() {
	m.cond.L.Lock()
	m.busy = false
	m.cond.Signal()
	m.cond.L.Unlock()
}

type SpinLock struct{ held atomic.Bool }

func (s *SpinLock) Lock() {
	for tries := 1; !s.held.CompareAndSwap(false, true); tries++ {
		if tries%256 == 0 {
			runtime.Gosched()
		}
	}
}
func (s *SpinLock) Unlock() { s.held.Store(false) }

type SpinWait struct{ held atomic.Bool }

func (s *SpinWait) Lock() {
	failures := 0
	for !s.held.CompareAndSwap(false, true) {
		if failures < 64 {
			failures++
		}
		if failures == 64 {
			time.Sleep(time.Microsecond)
		} else if failures > 16 {
			runtime.Gosched()
		}
	}
}
func (s *SpinWait) Unlock() { s.held.Store(false) }

func race(n, steps, mode int) result {
	r := result{make([][]byte, n), make([]int, n)}
	var mutex sync.Mutex
	sem := make(chan struct{}, 1)
	phase := barrier{cond: sync.NewCond(&sync.Mutex{}), total: n}
	mon := monitor{cond: sync.NewCond(&sync.Mutex{})}
	var spinLock SpinLock
	var spinWait SpinWait
	var place atomic.Int32
	var done sync.WaitGroup
	start := make(chan struct{})
	done.Add(n)
	for i := 0; i < n; i++ {
		r.tracks[i] = make([]byte, 0, steps)
		go func(id int) {
			defer done.Done()
			rng := rand.New(rand.NewSource(int64(42 + id)))
			<-start
			for j := 0; j < steps; j++ {
				c := byte(33 + rng.Intn(94))
				switch mode {
				case 0:
					mutex.Lock()
				case 1:
					sem <- struct{}{}
				case 2:
					phase.wait()
				case 3:
					spinLock.Lock()
				case 4:
					spinWait.Lock()
				case 5:
					mon.lock()
				}
				r.tracks[id] = append(r.tracks[id], c)
				if j+1 == steps {
					r.finish[place.Add(1)-1] = id
				}
				switch mode {
				case 0:
					mutex.Unlock()
				case 1:
					<-sem
				case 3:
					spinLock.Unlock()
				case 4:
					spinWait.Unlock()
				case 5:
					mon.unlock()
				}
			}
		}(i)
	}
	close(start)
	done.Wait()
	return r
}
