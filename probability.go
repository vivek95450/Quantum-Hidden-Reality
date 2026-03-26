package main

import (
	"math"
	"math/cmplx"
)

// Probability = square of the absolute magnitude of the complex amplitude |ψ|²
func probability(x float64, h HiddenVar, useHidden bool, noise float64) float64 {
	w := totalWave(x, h, useHidden)
	prob := math.Pow(cmplx.Abs(w), 2)
	
	// Decoherence: mix wave probability with uniform noise (0.0=pure wave, 1.0=pure noise)
	return (1.0-noise)*prob + noise*0.5
}
