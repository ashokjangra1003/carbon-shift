package main

import (
	"fmt"
)

type Input struct {
	Before    []int64 `json:"before"`
	After     []int64 `json:"after"`
	Intensity []int64 `json:"intensity"`
}

// Savings estimates the emissions difference from shifting equal work between hours.
func Savings(in Input) (int64, error) {
	var zero int64
	n := len(in.Before)
	if n == 0 || n > 8760 || len(in.After) != n || len(in.Intensity) != n {
		return zero, fmt.Errorf("align hourly data")
	}
	var energy, grams int64
	for i, a := range in.Before {
		b, g := in.After[i], in.Intensity[i]
		if min(a, b, g) < 0 || max(a, b, g) > 1e6 {
			return zero, fmt.Errorf("values must be in 0..1000000")
		}
		energy += a - b
		grams += (a - b) * g
	}
	if energy != 0 {
		return zero, fmt.Errorf("energy totals differ")
	}
	return grams, nil
}
