package main

import (
	"math"
)

// RunBellTest follows the CHSH inequality procedure.
func RunBellTest(numPairs int) (float64, bool) {
	// Optimal CHSH angles (radians)
	// Alice: 0, 45 deg
	a, ap := 0.0, 45.0*math.Pi/180.0
	// Bob: 22.5, 67.5 deg
	b, bp := 22.5*math.Pi/180.0, 67.5*math.Pi/180.0

	e_ab := correlate(numPairs, a, b)
	e_abp := correlate(numPairs, a, bp)
	e_apb := correlate(numPairs, ap, b)
	e_apbp := correlate(numPairs, ap, bp)

	// CHSH value: S = E(a,b) - E(a,b') + E(a',b) + E(a',b')
	s := e_ab - e_abp + e_apb + e_apbp
	return s, math.Abs(s) > 2.0
}

func correlate(pairs int, angleA, angleB float64) float64 {
	sum := 0.0
	for i := 0; i < pairs; i++ {
		p1, p2 := GenerateEntangledPair()
		// Alice measures first
		resA := p1.Measure(angleA, nil, nil)
		// Bob measures after collapse
		resB := p2.Measure(angleB, &resA, &angleA)
		sum += float64(resA * resB)
	}
	return sum / float64(pairs)
}
