package main

import (
	"fmt"
	"slices"
	"testing"
)

func TestParallelGivesTheSameResult(t *testing.T) {
	setup := func() {
		for i := range positions {
			positions[i], velocities[i] = Vec{X: float64(i)}, Vec{X: 1, Y: 0.5}
		}
	}
	setup()
	sequential(entities, steer)
	sequential(entities, move)
	want := slices.Clone(positions)
	for name, schedule := range map[string]func(int, job){"perEntity": perEntity, "chunks": chunks} {
		setup()
		schedule(entities, steer)
		schedule(entities, move)
		if !slices.Equal(positions, want) {
			t.Errorf("%s gives different positions", name)
		}
	}
}

func BenchmarkSystem(b *testing.B) {
	systems := []struct {
		name string
		run  job
	}{{"move", move}, {"steer", steer}}
	schedules := []struct {
		name string
		run  func(int, job)
	}{{"sequential", sequential}, {"perEntity", perEntity}, {"chunks", chunks}}
	for _, system := range systems {
		for _, n := range []int{1_000, entities} {
			for _, schedule := range schedules {
				b.Run(fmt.Sprintf("%s/%d/%s", system.name, n, schedule.name), func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						schedule.run(n, system.run)
					}
				})
			}
		}
	}
}
