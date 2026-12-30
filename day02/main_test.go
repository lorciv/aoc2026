package main

import "testing"

func TestTravel(t *testing.T) {
	tests := []struct {
		program  string
		distance int
	}{
		{program: "obbvb", distance: 16},
		{program: "roygbv", distance: 11},
		{program: "vbgyor", distance: 30},
		{program: "vvvvvv", distance: 35},
	}

	for _, c := range tests {
		if got := travel(c.program); got != c.distance {
			t.Errorf("travel(%s) = %d, want %d", c.program, got, c.distance)
		}
	}
}
