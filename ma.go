package chronoscalc

import "fmt"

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
	_, last, err := emaLastTwo(values, period)
	return last, err
}

// emaLastTwo menghitung dua EMA terakhir tanpa mengalokasikan series penuh.
// Index sebelum period bernilai seed SMA, sama seperti definisi series
// sebelumnya, sehingga prev adalah EMA pada index len(values)-2 — termasuk
// saat index itu masih berupa seed. Nilai non-finite di index mana pun
// ditolak selama perhitungan.
func emaLastTwo(values []float64, period int) (prev, last float64, err error) {
	if period <= 0 {
		return 0, 0, fmt.Errorf("%w: period harus > 0", ErrInvalidPeriod)
	}
	if len(values) < period {
		return 0, 0, fmt.Errorf("%w: butuh %d nilai, tersedia %d", ErrNotEnoughData, period, len(values))
	}

	var sum float64
	for i := 0; i < period; i++ {
		if err := checkFinite(values[i], i); err != nil {
			return 0, 0, err
		}
		sum += values[i]
	}

	ema := sum / float64(period)
	prev = ema
	k := 2.0 / float64(period+1)
	for i := period; i < len(values); i++ {
		if err := checkFinite(values[i], i); err != nil {
			return 0, 0, err
		}
		prev = ema
		ema = values[i]*k + ema*(1-k)
	}
	return prev, ema, nil
}

func checkFinite(v float64, i int) error {
	if !isFinite(v) {
		return fmt.Errorf("%w: nilai index %d bukan angka finite", ErrInvalidCandle, i)
	}
	return nil
}

func validateValues(values []float64) error {
	for i, v := range values {
		if err := checkFinite(v, i); err != nil {
			return err
		}
	}
	return nil
}
