package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	rand.Seed(time.Now().UnixNano())

	fmt.Println("=== QUANTUM PLAYGROUND: STARTING SIMULATIONS ===")

	// 1. DOUBLE-SLIT SIMULATION
	fmt.Println("\n[1] Running Double-Slit Experiment...")
	fmt.Printf("    (Noise/Decoherence Level: %.2f)\n", 0.5) // Let's set 50% noise
	
	points := make([]float64, screenPoints)
	probs := make([]float64, screenPoints)

	h := HiddenVar{
		lambda: 0.1,
	}

	useHidden := true
	noise := 0.5 // 50% decoherence
	for i := 0; i < screenPoints; i++ {
		x := (float64(i)/float64(screenPoints) - 0.5) * screenWidth
		points[i] = x
		probs[i] = probability(x, h, useHidden, noise)
	}

	probs = normalize(probs)
	hits := make([]int, screenPoints)
	for i := 0; i < numParticles; i++ {
		idx := sample(probs)
		hits[idx]++
	}

	// Visualization
	fmt.Println("\nDetected Interference Pattern (Particle Distribution):")
	for i, h := range hits {
		if i % 5 == 0 { // Show every 5th line to save terminal space
			fmt.Printf("%3d: %s\n", i, drawBar(h))
		}
	}

	// Export to CSV & SVG
	csvFile := "interference_data.csv"
	svgFile := "interference_pattern.svg"
	ExportHistogram(csvFile, hits)
	if err := ExportSVG(svgFile, hits); err != nil {
		fmt.Printf("Error exporting SVG: %v\n", err)
	} else {
		fmt.Printf("\n✅ Data exported to:\n   - %s (RAW DATA)\n   - %s (VISUAL GRAPH)\n", csvFile, svgFile)
	}

	// 2. BELL TEST (CHSH INEQUALITY)
	fmt.Println("\n[2] Running Bell Test (CHSH Inequality)...")
	fmt.Println("    (Tests if nature is 'locally real' or 'non-local quantum')")
	
	s, violated := RunBellTest(100000)
	
	fmt.Printf("\nCHSH Correlation Value (S) = %.4f\n", s)
	fmt.Printf("Classical Limit = 2.0\n")
	
	if violated {
		fmt.Println("🚀 BELL INEQUALITY VIOLATED! Nature is non-local.")
	} else {
		fmt.Println("❌ NO VIOLATION. Pattern follows classical realism.")
	}

	fmt.Println("\n=== SIMULATIONS COMPLETE ===")
}

// drawBar creates a simple ASCII representation of the hit count.
func drawBar(n int) string {
	scale := n / 10
	if scale == 0 && n > 0 {
		scale = 1
	}
	bar := ""
	for i := 0; i < scale; i++ {
		bar += "█"
	}
	return bar
}
