package chronoscalc

import "fmt"

// RSI menghitung Relative Strength Index terakhir dengan smoothing Wilder.
//
// Rata-rata gain/loss pertama adalah SMA dari period perubahan harga
// pertama, lalu diperbarui dengan (avg*(period-1)+nilai)/period. RSI
// bernilai 100*avgGain/(avgGain+avgLoss); harga datar (gain dan loss nol)
// menghasilkan 50. Butuh minimal period+1 nilai.
func RSI(values []float64, period int) (float64, error) {
	if period <= 0 {
		return 0, fmt.Errorf("%w: period harus > 0", ErrInvalidPeriod)
	}
	if len(values) < period+1 {
		return 0, fmt.Errorf("%w: butuh %d nilai, tersedia %d", ErrNotEnoughData, period+1, len(values))
	}
	if err := validateValues(values); err != nil {
		return 0, err
	}

	var avgGain, avgLoss float64
	for i := 1; i <= period; i++ {
		gain, loss := change(values[i] - values[i-1])
		avgGain += gain
		avgLoss += loss
	}
	avgGain /= float64(period)
	avgLoss /= float64(period)

	for i := period + 1; i < len(values); i++ {
		gain, loss := change(values[i] - values[i-1])
		avgGain = (avgGain*float64(period-1) + gain) / float64(period)
		avgLoss = (avgLoss*float64(period-1) + loss) / float64(period)
	}

	if avgGain+avgLoss == 0 {
		return 50, nil
	}
	return 100 * avgGain / (avgGain + avgLoss), nil
}

func change(d float64) (gain, loss float64) {
	if d >= 0 {
		return d, 0
	}
	return 0, -d
}
