package chronoscalc

import (
	"errors"
	"math"
	"testing"
)

func TestSMA(t *testing.T) {
	got, err := SMA([]float64{1, 2, 3, 4, 5}, 5)
	if err != nil {
		t.Fatalf("SMA: %v", err)
	}
	if got != 3 {
		t.Errorf("SMA = %v, mau 3", got)
	}

	// Hanya period nilai terakhir yang dipakai.
	got, err = SMA([]float64{99, 99, 1, 2, 3}, 3)
	if err != nil {
		t.Fatalf("SMA: %v", err)
	}
	if got != 2 {
		t.Errorf("SMA = %v, mau 2", got)
	}
}

func TestSMAInvalidPeriod(t *testing.T) {
	for _, period := range []int{0, -1} {
		if _, err := SMA([]float64{1, 2, 3}, period); !errors.Is(err, ErrInvalidPeriod) {
			t.Errorf("period %d: err = %v, mau ErrInvalidPeriod", period, err)
		}
	}
}

func TestSMANotEnoughData(t *testing.T) {
	if _, err := SMA([]float64{1, 2, 3}, 4); !errors.Is(err, ErrNotEnoughData) {
		t.Errorf("err = %v, mau ErrNotEnoughData", err)
	}
}

func TestSMARejectsNonFinite(t *testing.T) {
	for _, v := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, err := SMA([]float64{1, v, 3}, 3); !errors.Is(err, ErrInvalidCandle) {
			t.Errorf("nilai %v: err = %v, mau ErrInvalidCandle", v, err)
		}
	}
}

func TestEMA(t *testing.T) {
	closes := make([]float64, 10)
	for i := range closes {
		closes[i] = float64(i + 1)
	}
	got, err := EMA(closes, 5)
	if err != nil {
		t.Fatalf("EMA: %v", err)
	}
	if got != 8.0 {
		t.Errorf("EMA = %v, mau 8.0", got)
	}

	if _, err := EMA([]float64{1, 2, 3}, 5); !errors.Is(err, ErrNotEnoughData) {
		t.Errorf("err = %v, mau ErrNotEnoughData", err)
	}
	if _, err := EMA(closes, 0); !errors.Is(err, ErrInvalidPeriod) {
		t.Errorf("err = %v, mau ErrInvalidPeriod", err)
	}
}

func TestEMASeries(t *testing.T) {
	series, err := emaSeries([]float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, 5)
	if err != nil {
		t.Fatalf("emaSeries: %v", err)
	}
	want := []float64{3, 3, 3, 3, 3, 4, 5, 6, 7, 8}
	for i := range want {
		if series[i] != want[i] {
			t.Errorf("series[%d] = %v, mau %v", i, series[i], want[i])
		}
	}
}
