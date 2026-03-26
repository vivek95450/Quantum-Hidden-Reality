package main

// Normalize probabilities so they sum to 1.
func normalize(probs []float64) []float64 {
	sum := 0.0
	for _, p := range probs {
		sum += p
	}
	for i := range probs {
		probs[i] /= sum
	}
	return probs
}
