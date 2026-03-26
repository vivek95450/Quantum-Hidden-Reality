package main

import (
	"math"
)


// Combine waves + optional hidden variable tweak using complex amplitudes.
func totalWave(x float64, h HiddenVar, useHidden bool) complex128 {
	const slitDistance = 1.0
	slit1 := -slitDistance / 2
	slit2 := slitDistance / 2

	w1 := wave(x, slit1)
	w2 := wave(x, slit2)

	if useHidden {
		// 🔥 HIDDEN REALITY HOOK:
		// Reality 'ripples' across the screen
		ripple := math.Sin(x * 5.0) 
		return w1 + w2 + complex(h.lambda*ripple, 0)*(w1-w2)
	}

	return w1 + w2
}
