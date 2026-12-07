package main

import "testing"

// zoomed past the peaks' own detail: values ease between neighbours, no steps
func TestPeakWindowNoSteps(t *testing.T) {
	p := []float64{0, 1, 0, 1, 0}
	w, top := peakWindow(p, 0, 0.5, 64)
	if len(w) != 64 || top <= 0 {
		t.Fatalf("len %d top %v", len(w), top)
	}
	same := 0
	for k := 1; k < len(w); k++ {
		if w[k] == w[k-1] {
			same++
		}
	}
	if same > 4 {
		t.Fatalf("stepped: %d flat runs %v", same, w)
	}
	// zoomed out: the loudest peak a column covers is kept
	q := make([]float64, 1000)
	q[501] = 1
	w, _ = peakWindow(q, 0, 1, 10)
	if w[5] != 1 {
		t.Fatalf("lost the peak: %v", w)
	}
}
