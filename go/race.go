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
func race(n, steps, mode int) result {
	r := result{make([][]byte, n), make([]int, n)}
	var mutex sync.Mutex
	sem := make(chan struct{}, 1)
	phase := barrier{cond: sync.NewCond(&sync.Mutex{}), total: n}
	mon := monitor{cond: sync.NewCond(&sync.Mutex{})}
	var held atomic.Bool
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
				case 3, 4:
					for tries := 0; !held.CompareAndSwap(false, true); tries++ {
						if mode == 4 && tries >= 64 {
							time.Sleep(time.Microsecond)
						} else if (mode == 4 && tries >= 16) || tries%256 == 255 {
							runtime.Gosched()
						}
					}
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
				case 3, 4:
					held.Store(false)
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
