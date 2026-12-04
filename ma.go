package chronoscalc

import (
	"fmt"
	"math"
)

// SMA menghitung rata-rata sederhana dari period nilai terakhir.
func SMA(values []float64, period int) (float64, error) {
	if period <= 0 {
		return 0, fmt.Errorf("%w: period harus > 0", ErrInvalidPeriod)
	}
	if len(values) < period {
		return 0, fmt.Errorf("%w: butuh %d nilai, tersedia %d", ErrNotEnoughData, period, len(values))
	}
	if err := validateValues(values); err != nil {
		return 0, err
	}

	var sum float64
	for _, v := range values[len(values)-period:] {
		sum += v
	}
	return sum / float64(period), nil
}

// EMA menghitung exponential moving average dengan SMA dari period nilai
// pertama sebagai seed.
func EMA(values []float64, period int) (float64, error) {
	series, err := emaSeries(values, period)
	if err != nil {
		return 0, err
	}
	return series[len(series)-1], nil
}

// emaSeries mengembalikan nilai EMA untuk setiap index. Index sebelum period
// diisi dengan seed SMA supaya deteksi cross tetap punya nilai pembanding.
func emaSeries(values []float64, period int) ([]float64, error) {
	if period <= 0 {
		return nil, fmt.Errorf("%w: period harus > 0", ErrInvalidPeriod)
	}
	if len(values) < period {
		return nil, fmt.Errorf("%w: butuh %d nilai, tersedia %d", ErrNotEnoughData, period, len(values))
	}
	if err := validateValues(values); err != nil {
		return nil, err
	}

	k := 2.0 / float64(period+1)
	series := make([]float64, len(values))

	var sum float64
	for i := 0; i < period; i++ {
		sum += values[i]
	}
	seed := sum / float64(period)

	for i := 0; i < period; i++ {
		series[i] = seed
	}
	for i := period; i < len(values); i++ {
		series[i] = values[i]*k + series[i-1]*(1-k)
	}
	return series, nil
}

func validateValues(values []float64) error {
	for i, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("%w: nilai index %d bukan angka finite", ErrInvalidCandle, i)
		}
	}
	return nil
}
