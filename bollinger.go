package chronoscalc

import (
	"fmt"
	"math"
)

const (
	defaultBollingerPeriod     = 20
	defaultBollingerDeviations = 2.0
)

// Bollinger menghitung Bollinger Bands terakhir dengan periode 20 dan
// deviasi 2.0.
func Bollinger(values []float64) (BollingerResult, error) {
	return BollingerWith(values, defaultBollingerPeriod, defaultBollingerDeviations)
}

// BollingerWith menghitung Bollinger Bands terakhir dengan periode dan
// pengali deviasi bebas.
//
// Band tengah adalah SMA period nilai terakhir. Band atas/bawah berjarak
// deviations kali standar deviasi populasi (dibagi period) dari band tengah.
func BollingerWith(values []float64, period int, deviations float64) (BollingerResult, error) {
	if period <= 0 {
		return BollingerResult{}, fmt.Errorf("%w: period harus > 0", ErrInvalidPeriod)
	}
	if !isFinite(deviations) || deviations <= 0 {
		return BollingerResult{}, fmt.Errorf("%w: deviasi harus > 0 dan finite", ErrInvalidOption)
	}
	if len(values) < period {
		return BollingerResult{}, fmt.Errorf("%w: butuh %d nilai, tersedia %d", ErrNotEnoughData, period, len(values))
	}
	if err := validateValues(values); err != nil {
		return BollingerResult{}, err
	}

	window := values[len(values)-period:]
	var sum float64
	for _, v := range window {
		sum += v
	}
	middle := sum / float64(period)

	var squared float64
	for _, v := range window {
		diff := v - middle
		squared += diff * diff
	}
	offset := deviations * math.Sqrt(squared/float64(period))

	return BollingerResult{
		Upper:  middle + offset,
		Middle: middle,
		Lower:  middle - offset,
	}, nil
}
