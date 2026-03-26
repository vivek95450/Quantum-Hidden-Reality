package main

import (
	"math"
	"math/cmplx"
)

// Wave from a slit returning complex amplitude ψ(x) = e^(i * phase).
func wave(x, slitPos float64) complex128 {
	const screenDistance = 10.0
	const wavelength = 0.1

	distance := math.Sqrt(math.Pow(x-slitPos, 2) + math.Pow(screenDistance, 2))
	phase := 2 * math.Pi * distance / wavelength

	// Real QM: ψ = e^(i * phase)
	return cmplx.Exp(complex(0, phase))
}
