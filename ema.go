package chronoscalc

import "fmt"

// EMATrend membandingkan EMA20 dan EMA50 terakhir.
func EMATrend(rows []Candle) (EMATrendResult, error) {
	return EMATrendWith(rows, 20, 50)
}

// EMATrendWith membandingkan dua EMA dengan periode bebas.
// short harus lebih kecil dari long.
func EMATrendWith(rows []Candle, short, long int) (EMATrendResult, error) {
	if short <= 0 || long <= 0 {
		return EMATrendResult{}, fmt.Errorf("%w: period harus > 0", ErrInvalidPeriod)
	}
	if short >= long {
		return EMATrendResult{}, fmt.Errorf("%w: short (%d) harus lebih kecil dari long (%d)", ErrInvalidOption, short, long)
	}

	norm, err := normalize(rows)
	if err != nil {
		return EMATrendResult{}, err
	}
	if len(norm) < long {
		return EMATrendResult{}, fmt.Errorf("%w: butuh minimal %d candle, tersedia %d", ErrNotEnoughData, long, len(norm))
	}

	closes := closesOf(norm)
	shortEMA, err := EMA(closes, short)
	if err != nil {
		return EMATrendResult{}, err
	}
	longEMA, err := EMA(closes, long)
	if err != nil {
		return EMATrendResult{}, err
	}

	trend := TrendNeutral
	switch {
	case shortEMA > longEMA:
		trend = TrendBullish
	case shortEMA < longEMA:
		trend = TrendBearish
	}

	last := norm[len(norm)-1]
	return EMATrendResult{
		Pair:        last.Pair,
		AsOf:        last.Date,
		Close:       last.Close,
		ShortPeriod: short,
		LongPeriod:  long,
		ShortEMA:    ptr(shortEMA),
		LongEMA:     ptr(longEMA),
		Trend:       trend,
		RowsCount:   len(norm),
	}, nil
}

// EMACross mendeteksi apakah Close terakhir menembus EMA20.
func EMACross(rows []Candle) (EMACrossResult, error) {
	return EMACrossWith(rows, 20)
}

// EMACrossWith mendeteksi perpotongan Close dengan EMA pada periode tertentu.
func EMACrossWith(rows []Candle, period int) (EMACrossResult, error) {
	if period <= 0 {
		return EMACrossResult{}, fmt.Errorf("%w: period harus > 0", ErrInvalidPeriod)
	}

	norm, err := normalize(rows)
	if err != nil {
		return EMACrossResult{}, err
	}
	if len(norm) < period+1 {
		return EMACrossResult{}, fmt.Errorf("%w: butuh minimal %d candle, tersedia %d", ErrNotEnoughData, period+1, len(norm))
	}

	closes := closesOf(norm)
	series, err := emaSeries(closes, period)
	if err != nil {
		return EMACrossResult{}, err
	}

	last := len(closes) - 1
	res := EMACrossResult{
		Pair:      norm[last].Pair,
		AsOf:      norm[last].Date,
		Close:     closes[last],
		PrevClose: closes[last-1],
		Period:    period,
		EMA:       ptr(series[last]),
		PrevEMA:   ptr(series[last-1]),
		CrossType: CrossNone,
		RowsCount: len(norm),
	}

	switch {
	case res.PrevClose < *res.PrevEMA && res.Close > *res.EMA:
		res.CrossType = CrossBullish
	case res.PrevClose > *res.PrevEMA && res.Close < *res.EMA:
		res.CrossType = CrossBearish
	}
	return res, nil
}
