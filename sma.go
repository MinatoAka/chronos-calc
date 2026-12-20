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

	last := norm[len(norm)-1]

	return SMATrendResult{
		Pair:      last.Pair,
		AsOf:      last.Date,
		Close:     last.Close,
		SMA20:     smaCandlePtr(norm, 20),
		SMA50:     smaCandlePtr(norm, 50),
		SMA200:    smaCandlePtr(norm, 200),
		RowsCount: len(norm),
	}, nil
}

// smaCandlePtr menghitung SMA dari period Close terakhir pada candle yang
// sudah dinormalize, atau nil kalau data belum cukup.
func smaCandlePtr(rows []Candle, period int) *float64 {
	if len(rows) < period {
		return nil
	}
	var sum float64
	for _, r := range rows[len(rows)-period:] {
		sum += r.Close
	}
	return ptr(sum / float64(period))
}
