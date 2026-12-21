package chronoscalc

import "fmt"

const (
	defaultMACDShort  = 12
	defaultMACDLong   = 26
	defaultMACDSignal = 9
)

// MACD menghitung MACD, garis signal, dan histogram terakhir dengan periode
// bawaan 12, 26, dan 9.
func MACD(values []float64) (MACDResult, error) {
	return MACDWith(values, defaultMACDShort, defaultMACDLong, defaultMACDSignal)
}

// MACDWith menghitung MACD dengan periode bebas.
//
// Garis MACD adalah EMA short dikurangi EMA long (seed SMA, sama seperti
// EMA). Garis signal adalah EMA dari garis MACD dengan seed SMA dari signal
// nilai MACD pertama, yang mulai terbentuk di index long-1. Karena itu data
// minimum adalah long+signal-1 nilai.
func MACDWith(values []float64, short, long, signal int) (MACDResult, error) {
	if short <= 0 || long <= 0 || signal <= 0 {
		return MACDResult{}, fmt.Errorf("%w: period harus > 0", ErrInvalidPeriod)
	}
	if short >= long {
		return MACDResult{}, fmt.Errorf("%w: short (%d) harus lebih kecil dari long (%d)", ErrInvalidOption, short, long)
	}
	if min := long + signal - 1; len(values) < min {
		return MACDResult{}, fmt.Errorf("%w: butuh minimal %d nilai, tersedia %d", ErrNotEnoughData, min, len(values))
	}
	if err := validateValues(values); err != nil {
		return MACDResult{}, err
	}

	var sumShort, sumLong float64
	for i := 0; i < long; i++ {
		sumLong += values[i]
		if i < short {
			sumShort += values[i]
		}
	}
	shortEMA := sumShort / float64(short)
	longEMA := sumLong / float64(long)
	kShort := 2.0 / float64(short+1)
	kLong := 2.0 / float64(long+1)
	kSignal := 2.0 / float64(signal+1)

	var macd, signalEMA, signalSeedSum float64
	macdCount := 0
	for i, v := range values {
		if i >= short {
			shortEMA = v*kShort + shortEMA*(1-kShort)
		}
		if i >= long {
			longEMA = v*kLong + longEMA*(1-kLong)
		}
		if i < long-1 {
			continue
		}

		macd = shortEMA - longEMA
		macdCount++
		switch {
		case macdCount < signal:
			signalSeedSum += macd
		case macdCount == signal:
			signalSeedSum += macd
			signalEMA = signalSeedSum / float64(signal)
		default:
			signalEMA = macd*kSignal + signalEMA*(1-kSignal)
		}
	}

	return MACDResult{
		MACD:      macd,
		Signal:    signalEMA,
		Histogram: macd - signalEMA,
	}, nil
}
