package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
)

// ExportHistogram saves your double-slit hits to a CSV.
func ExportHistogram(filename string, hits []int) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Header
	writer.Write([]string{"Bin", "Hits"})

	for i, hit := range hits {
		writer.Write([]string{strconv.Itoa(i), strconv.Itoa(hit)})
	}

	return nil
}

// ExportSVG creates a high-resolution SVG graph of the interference pattern.
func ExportSVG(filename string, hits []int) error {
	const (
		width  = 1000
		height = 500
		margin = 50
	)

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	fmt.Fprintf(file, "<svg width='%d' height='%d' xmlns='http://www.w3.org/2000/svg'>\n", width, height)
	fmt.Fprintf(file, "<rect width='100%%' height='100%%' fill='#f8f9fa'/>\n")

	// Find max hits for scaling
	maxHits := 1
	for _, h := range hits {
		if h > maxHits {
			maxHits = h
		}
	}

	chartWidth := width - 2*margin
	chartHeight := height - 2*margin
	barWidth := float64(chartWidth) / float64(len(hits))

	// Draw Axes
	fmt.Fprintf(file, "<line x1='%d' y1='%d' x2='%d' y2='%d' stroke='black' stroke-width='2'/>\n", margin, height-margin, width-margin, height-margin)
	fmt.Fprintf(file, "<line x1='%d' y1='%d' x2='%d' y2='%d' stroke='black' stroke-width='2'/>\n", margin, margin, margin, height-margin)

	// Plot Bins
	for i, h := range hits {
		x := float64(margin) + float64(i)*barWidth
		normHeight := (float64(h) / float64(maxHits)) * float64(chartHeight)
		y := float64(height-margin) - normHeight
		
		fmt.Fprintf(file, "<rect x='%.2f' y='%.2f' width='%.2f' height='%.2f' fill='#007bff' opacity='0.7'>\n", x, y, barWidth, normHeight)
		fmt.Fprintf(file, "  <title>Bin %d: %d hits</title>\n", i, h)
		fmt.Fprintf(file, "</rect>\n")
	}

	fmt.Fprintf(file, "<text x='%d' y='%d' font-family='sans-serif' font-size='20' text-anchor='middle'>Quantum Interference Pattern (Hits Distribution)</text>\n", width/2, margin-10)
	fmt.Fprintf(file, "</svg>\n")

	return nil
}
