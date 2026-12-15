package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRace(t *testing.T) {
	for mode, name := range modes {
		t.Run(name, func(t *testing.T) {
			for _, n := range []int{1, 5, 12} {
				r := race(n, 80, mode)
				seen := make([]bool, n)
				for _, id := range r.finish {
					if seen[id] || len(r.tracks[id]) != 80 {
						t.Fatal("finish", id)
					}
					seen[id] = true
					for _, c := range r.tracks[id] {
						if c < 33 || c > 126 {
							t.Fatal(c)
						}
					}
				}
			}
		})
	}
}
func TestRecruits(t *testing.T) {
	var data []recruit
	for _, line := range []string{`"А Б" 2000-02-29 1 "1" Б`, `"К" 2002-10-10 2 "1" А "2" В`, `"Н" 2005-05-04 0`, `"Е" 2005-01-01 1 "3" А`} {
		r, err := readRecruit(strings.NewReader(line))
		if err != nil {
			t.Fatal(err)
		}
		data = append(data, r)
	}
	for _, n := range []int{1, 3, 7} {
		out := make([]byte, len(data))
		process(data, n, out)
		if !bytes.Equal(out, []byte{1, 0, 0, 1}) {
			t.Fatal(out)
		}
	}
	for _, line := range []string{`"А" 2001-02-29 0`, `"Б" 2000-03-01 1 "1" X`, `"В" 2000-03-01 -1`} {
		if _, err := readRecruit(strings.NewReader(line)); err == nil {
			t.Fatal(line)
		}
	}
}
func TestPhilosophers(t *testing.T) {
	for _, n := range []int{2, 5, 8} {
		meals, peak := philosophers(n, 4)
		if peak < 1 || peak > n/2 {
			t.Fatal(peak)
		}
		for _, v := range meals {
			if v != 4 {
				t.Fatal(meals)
			}
		}
	}
}
