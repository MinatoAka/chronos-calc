package chronoscalc

import (
	"errors"
	"math"
	"testing"
)

// macdSeries membuat 40 nilai deterministik untuk membandingkan MACD dengan
// perhitungan referensi independen.
func macdSeries() []float64 {
	values := make([]float64, 40)
	for i := range values {
		values[i] = 100 + float64((i*37)%11) + float64(i%4)
	}
	return values
}

func TestMACD(t *testing.T) {
	res, err := MACD(macdSeries())
	if err != nil {
		t.Fatalf("MACD: %v", err)
	}
	if want := 0.010071714477760452; math.Abs(res.MACD-want) > 1e-9 {
		t.Errorf("MACD = %v, mau %v", res.MACD, want)
	}
	if want := -0.027166345173485693; math.Abs(res.Signal-want) > 1e-9 {
		t.Errorf("Signal = %v, mau %v", res.Signal, want)
	}
	if math.Abs(res.Histogram-(res.MACD-res.Signal)) > 1e-12 {
		t.Errorf("Histogram = %v, mau MACD-Signal = %v", res.Histogram, res.MACD-res.Signal)
	}

	// Data minimum default: 26+9-1 = 34 nilai; signal masih berupa seed SMA.
	res, err = MACD(macdSeries()[:34])
	if err != nil {
		t.Fatalf("MACD 34 nilai: %v", err)
	}
	if want := -0.23582564600597777; math.Abs(res.MACD-want) > 1e-9 {
		t.Errorf("MACD 34 nilai = %v, mau %v", res.MACD, want)
	}
	if want := 0.03298256587186504; math.Abs(res.Signal-want) > 1e-9 {
		t.Errorf("Signal 34 nilai = %v, mau %v", res.Signal, want)
	}
}

func TestMACDErors(t *testing.T) {
	values := macdSeries()
	if _, err := MACDWith(values, 26, 12, 9); !errors.Is(err, ErrInvalidOption) {
		t.Errorf("short>=long: err = %v, mau ErrInvalidOption", err)
	}
	if _, err := MACDWith(values, 12, 26, 0); !errors.Is(err, ErrInvalidPeriod) {
		t.Errorf("signal 0: err = %v, mau ErrInvalidPeriod", err)
	}
	if _, err := MACD(values[:33]); !errors.Is(err, ErrNotEnoughData) {
		t.Errorf("33 nilai: err = %v, mau ErrNotEnoughData", err)
	}

	bad := macdSeries()
	bad[39] = math.NaN()
	if _, err := MACD(bad); !errors.Is(err, ErrInvalidCandle) {
		t.Errorf("NaN: err = %v, mau ErrInvalidCandle", err)
	}
}
