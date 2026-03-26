package main

import "math/rand"

// Sample detection (particle hit) from the probability distribution.
func sample(probs []float64) int {
	r := rand.Float64()
	cum := 0.0
	for i, p := range probs {
		cum += p
		if r < cum {
			return i
		}
	}
	return len(probs) - 1
}
