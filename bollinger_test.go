package chronoscalc

import (
	"errors"
	"math"
	"testing"
)

func TestBollinger(t *testing.T) {
	values := make([]float64, 20)
	flat := make([]float64, 20)
	for i := range values {
		values[i] = float64(i + 1)
		flat[i] = 50
	}

	// Band tengah 10.5; standar deviasi populasi 1..20 adalah sqrt(33.25).
	res, err := Bollinger(values)
	if err != nil {
		t.Fatalf("Bollinger: %v", err)
	}
	if math.Abs(res.Middle-10.5) > 1e-12 {
		t.Errorf("Middle = %v, mau 10.5", res.Middle)
	}
	if want := 22.032562594670796; math.Abs(res.Upper-want) > 1e-9 {
		t.Errorf("Upper = %v, mau %v", res.Upper, want)
	}
	if want := -1.032562594670796; math.Abs(res.Lower-want) > 1e-9 {
		t.Errorf("Lower = %v, mau %v", res.Lower, want)
	}

	res, err = Bollinger(flat)
	if err != nil {
		t.Fatalf("Bollinger datar: %v", err)
	}
	if res.Upper != 50 || res.Middle != 50 || res.Lower != 50 {
		t.Errorf("Bollinger datar = %+v, mau semua 50", res)
	}
}

func TestBollingerErrors(t *testing.T) {
	values := make([]float64, 20)
	if _, err := BollingerWith(values, 0, 2); !errors.Is(err, ErrInvalidPeriod) {
		t.Errorf("period 0: err = %v, mau ErrInvalidPeriod", err)
	}
	for _, deviations := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		if _, err := BollingerWith(values, 20, deviations); !errors.Is(err, ErrInvalidOption) {
			t.Errorf("deviasi %v: err = %v, mau ErrInvalidOption", deviations, err)
		}
	}
	if _, err := Bollinger(values[:10]); !errors.Is(err, ErrNotEnoughData) {
		t.Errorf("data kurang: err = %v, mau ErrNotEnoughData", err)
	}

	bad := make([]float64, 20)
	bad[19] = math.Inf(1)
	if _, err := Bollinger(bad); !errors.Is(err, ErrInvalidCandle) {
		t.Errorf("Inf: err = %v, mau ErrInvalidCandle", err)
	}
}
