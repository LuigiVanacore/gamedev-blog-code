package main

import "testing"

func TestBothWaysOfFallingAgree(t *testing.T) {
	pos, vel, gravity := Vec{X: 1, Y: 2}, Vec{X: 10}, Vec{Y: 100}
	want := Vec{X: 6, Y: 14.5}
	if got := fall(pos, vel, gravity, 0.5); got != want {
		t.Errorf("fall: %v, want %v", got, want)
	}
	if got := fallInSteps(pos, vel, gravity, 0.5); got != want {
		t.Errorf("fallInSteps: %v, want %v", got, want)
	}
}
