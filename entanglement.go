package main

import (
	"math"
	"math/rand"
)

// Particle represents a quantum state in a specific basis.
type Particle struct {
	Angle float64 // The underlying spin/polarization angle
}

// GenerateEntangledPair creates two particles in a singlet state (opposite spins).
func GenerateEntangledPair() (Particle, Particle) {
	// Pick a random hidden angle for the original source
	angle := rand.Float64() * 2 * math.Pi
	return Particle{Angle: angle}, Particle{Angle: angle + math.Pi}
}

// Measure checks the particle state against a detector at a specific angle.
func (p Particle) Measure(detectorAngle float64, partnerResult *int, partnerAngle *float64) int {
	if partnerResult == nil {
		// First measurement is purely random
		if rand.Float64() < 0.5 {
			return 1
		}
		return -1
	}

	// Quantum Correlation: P(same) = (1 + cos(a-b))/2
	// For Singlet State (anti-correlated): it's opposite
	angleDiff := detectorAngle - *partnerAngle
	probSame := (1.0 + math.Cos(angleDiff)) / 2.0

	if rand.Float64() < probSame {
		return *partnerResult
	}
	return -*partnerResult
}
