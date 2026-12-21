package chronoscalc

import "fmt"

// ATR menghitung Average True Range terakhir dengan smoothing Wilder.
//
// True Range tiap candle (mulai index 1) adalah nilai terbesar dari
// High-Low, |High-Close sebelumnya|, dan |Low-Close sebelumnya|. ATR pertama
// adalah SMA dari period True Range pertama, lalu diperbarui dengan
// (atr*(period-1)+tr)/period. Karena itu butuh minimal period+1 candle.
//
// Input dinormalize lebih dulu (disortir, divalidasi, duplikat dibuang),
// sama seperti fungsi analisis candle lain.
func ATR(rows []Candle, period int) (float64, error) {
	if period <= 0 {
		return 0, fmt.Errorf("%w: period harus > 0", ErrInvalidPeriod)
	}

	norm, err := normalize(rows)
	if err != nil {
		return 0, err
	}
	if len(norm) < period+1 {
		return 0, fmt.Errorf("%w: butuh minimal %d candle, tersedia %d", ErrNotEnoughData, period+1, len(norm))
	}

	var sum float64
	for i := 1; i <= period; i++ {
		sum += trueRange(norm[i], norm[i-1].Close)
	}
	atr := sum / float64(period)
	for i := period + 1; i < len(norm); i++ {
		atr = (atr*float64(period-1) + trueRange(norm[i], norm[i-1].Close)) / float64(period)
	}
	return atr, nil
}

func trueRange(c Candle, prevClose float64) float64 {
	tr := c.High - c.Low
	if d := abs(c.High - prevClose); d > tr {
		tr = d
	}
	if d := abs(c.Low - prevClose); d > tr {
		tr = d
	}
	return tr
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
