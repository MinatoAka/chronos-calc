package chronoscalc

import (
	"testing"
	"time"
)

var baseDate = time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)

// day(n) mengembalikan tanggal ke-n (mulai 1) dari baseDate.
func day(n int) string {
	return baseDate.AddDate(0, 0, n-1).Format(DateLayout)
}

// candlesFromCloses membuat candle valid dengan OHLC seragam.
func candlesFromCloses(closes []float64) []Candle {
	out := make([]Candle, len(closes))
	for i, c := range closes {
		out[i] = Candle{
			Date:   day(i + 1),
			Pair:   "BTCIDR",
			Open:   c,
			High:   c,
			Low:    c,
			Close:  c,
			Volume: 1,
		}
	}
	return out
}

// generateCandles membuat candle datar dengan wick tetap.
func generateCandles(count int, basePrice float64) []Candle {
	out := make([]Candle, count)
	for i := 0; i < count; i++ {
		out[i] = Candle{
			Date:   day(i + 1),
			Pair:   "BTCIDR",
			Open:   basePrice,
			High:   basePrice + 10,
			Low:    basePrice - 10,
			Close:  basePrice,
			Volume: 1000,
		}
	}
	return out
}

func TestNormalizeDoesNotMutate(t *testing.T) {
	rows := generateCandles(5, 100)
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	before := append([]Candle(nil), rows...)
	if _, err := normalize(rows); err != nil {
		t.Fatalf("normalize: %v", err)
	}
	for i := range rows {
		if rows[i] != before[i] {
			t.Fatalf("input berubah di index %d", i)
		}
	}
}

func TestIsMonthEnd(t *testing.T) {
	tests := []struct {
		date string
		want bool
	}{
		{"2024-02-29", true},  // kabisat
		{"2024-02-28", false}, // belum akhir bulan
		{"2024-04-30", true},
		{"2024-01-01", false},
	}
	for _, tc := range tests {
		if got := isMonthEnd(tc.date); got != tc.want {
			t.Errorf("isMonthEnd(%s) = %v, mau %v", tc.date, got, tc.want)
		}
	}
}
