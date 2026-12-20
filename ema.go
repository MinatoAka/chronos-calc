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

	shortEMA, longEMA := emaTrendCandles(norm, short, long)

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

	prevEMA, ema := emaCandlesLastTwo(norm, period)

	last := len(norm) - 1
	res := EMACrossResult{
		Pair:      norm[last].Pair,
		AsOf:      norm[last].Date,
		Close:     norm[last].Close,
		PrevClose: norm[last-1].Close,
		Period:    period,
		EMA:       ptr(ema),
		PrevEMA:   ptr(prevEMA),
		CrossType: CrossNone,
		RowsCount: len(norm),
	}

	switch {
	case res.PrevClose < prevEMA && res.Close > ema:
		res.CrossType = CrossBullish
	case res.PrevClose > prevEMA && res.Close < ema:
		res.CrossType = CrossBearish
	}
	return res, nil
}

// emaCandlesLastTwo menghitung dua EMA terakhir dari Close candle yang sudah
// dinormalize (tervalidasi dan len(rows) >= period). Index sebelum period
// bernilai seed SMA, sama seperti emaLastTwo untuk []float64.
func emaCandlesLastTwo(rows []Candle, period int) (prev, last float64) {
	var sum float64
	for i := 0; i < period; i++ {
		sum += rows[i].Close
	}

	ema := sum / float64(period)
	prev = ema
	k := 2.0 / float64(period+1)
	for i := period; i < len(rows); i++ {
		prev = ema
		ema = rows[i].Close*k + ema*(1-k)
	}
	return prev, ema
}

// emaTrendCandles menghitung EMA short dan EMA long dari Close candle yang
// sudah dinormalize dalam satu pass. Asumsi: len(rows) >= long > short > 0.
func emaTrendCandles(rows []Candle, short, long int) (shortEMA, longEMA float64) {
	var sumShort, sumLong float64
	for i := 0; i < long; i++ {
		sumLong += rows[i].Close
		if i < short {
			sumShort += rows[i].Close
		}
	}

	shortEMA = sumShort / float64(short)
	longEMA = sumLong / float64(long)
	kShort := 2.0 / float64(short+1)
	kLong := 2.0 / float64(long+1)
	for i := short; i < long; i++ {
		v := rows[i].Close
		shortEMA = v*kShort + shortEMA*(1-kShort)
	}
	for i := long; i < len(rows); i++ {
		v := rows[i].Close
		shortEMA = v*kShort + shortEMA*(1-kShort)
		longEMA = v*kLong + longEMA*(1-kLong)
	}
	return shortEMA, longEMA
}
