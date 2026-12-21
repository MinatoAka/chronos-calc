package chronoscalc

import (
	"errors"
	"math"
	"testing"
)

func TestRSI(t *testing.T) {
	up := make([]float64, 15)
	down := make([]float64, 15)
	flat := make([]float64, 15)
	for i := range up {
		up[i] = float64(i + 1)
		down[i] = float64(15 - i)
		flat[i] = 100
	}

	if got, err := RSI(up, 14); err != nil || got != 100 {
		t.Errorf("RSI naik = %v, %v, mau 100", got, err)
	}
	if got, err := RSI(down, 14); err != nil || got != 0 {
		t.Errorf("RSI turun = %v, %v, mau 0", got, err)
	}
	if got, err := RSI(flat, 14); err != nil || got != 50 {
		t.Errorf("RSI datar = %v, %v, mau 50", got, err)
	}

	// Nilai referensi Wilder untuk seri campuran penutup di bawah.
	classic := []float64{
		44.34, 44.09, 44.15, 43.61, 44.33, 44.83, 45.10, 45.42, 45.84, 46.08,
		45.89, 46.03, 45.61, 46.28, 46.28, 46.00, 46.03, 46.41, 46.22, 46.13,
	}
	got, err := RSI(classic, 14)
	if err != nil {
		t.Fatalf("RSI: %v", err)
	}
	if want := 64.83896064236046; math.Abs(got-want) > 1e-9 {
		t.Errorf("RSI classic = %v, mau %v", got, want)
	}
}

func TestRSIErrors(t *testing.T) {
	if _, err := RSI([]float64{1, 2, 3}, 0); !errors.Is(err, ErrInvalidPeriod) {
		t.Errorf("period 0: err = %v, mau ErrInvalidPeriod", err)
	}
	// 14 nilai belum cukup untuk period 14 (butuh period+1).
	if _, err := RSI(make([]float64, 14), 14); !errors.Is(err, ErrNotEnoughData) {
		t.Errorf("data kurang: err = %v, mau ErrNotEnoughData", err)
	}
	values := make([]float64, 15)
	values[3] = math.NaN()
	if _, err := RSI(values, 14); !errors.Is(err, ErrInvalidCandle) {
		t.Errorf("NaN: err = %v, mau ErrInvalidCandle", err)
	}
}
