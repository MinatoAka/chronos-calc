package chronoscalc

import "fmt"

// SMATrend menghitung SMA 20/50/200 dari data candle.
//
// SMA yang datanya belum cukup dikembalikan sebagai nil, bukan error, supaya
// caller bisa memakai hasil apa adanya.
func SMATrend(rows []Candle) (SMATrendResult, error) {
	norm, err := normalize(rows)
	if err != nil {
		return SMATrendResult{}, err
	}
	if len(norm) < 2 {
		return SMATrendResult{}, fmt.Errorf("%w: butuh minimal 2 candle", ErrNotEnoughData)
	}

	closes := closesOf(norm)
	last := norm[len(norm)-1]

	return SMATrendResult{
		Pair:      last.Pair,
		AsOf:      last.Date,
		Close:     last.Close,
		SMA20:     smaPtr(closes, 20),
		SMA50:     smaPtr(closes, 50),
		SMA200:    smaPtr(closes, 200),
		RowsCount: len(norm),
	}, nil
}

func smaPtr(values []float64, period int) *float64 {
	v, err := SMA(values, period)
	if err != nil {
		return nil
	}
	return ptr(v)
}
