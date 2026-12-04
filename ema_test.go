package chronoscalc

import (
	"errors"
	"testing"
)

func TestEMATrend(t *testing.T) {
	up := make([]float64, 50)
	down := make([]float64, 50)
	flat := make([]float64, 50)
	for i := range up {
		up[i] = float64(100 + i*2)
		down[i] = float64(200 - i*2)
		flat[i] = 100
	}

	tests := []struct {
		name string
		rows []Candle
		want Trend
	}{
		{"uptrend", candlesFromCloses(up), TrendBullish},
		{"downtrend", candlesFromCloses(down), TrendBearish},
		{"flat", candlesFromCloses(flat), TrendNeutral},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := EMATrend(tc.rows)
			if err != nil {
				t.Fatalf("EMATrend: %v", err)
			}
			if got.Trend != tc.want {
				t.Errorf("Trend = %s, mau %s", got.Trend, tc.want)
			}
			if got.ShortPeriod != 20 || got.LongPeriod != 50 {
				t.Errorf("periode = (%d, %d), mau (20, 50)", got.ShortPeriod, got.LongPeriod)
			}
			if got.ShortEMA == nil || got.LongEMA == nil {
				t.Fatal("ShortEMA/LongEMA harus terisi")
			}
		})
	}
}

func TestEMATrendWith(t *testing.T) {
	closes := make([]float64, 60)
	for i := range closes {
		closes[i] = float64(100 + i)
	}

	got, err := EMATrendWith(candlesFromCloses(closes), 5, 10)
	if err != nil {
		t.Fatalf("EMATrendWith: %v", err)
	}
	if got.ShortPeriod != 5 || got.LongPeriod != 10 {
		t.Errorf("periode = (%d, %d), mau (5, 10)", got.ShortPeriod, got.LongPeriod)
	}
	if got.Trend != TrendBullish {
		t.Errorf("Trend = %s, mau BULLISH", got.Trend)
	}
}

func TestEMATrendInvalidOptions(t *testing.T) {
	rows := candlesFromCloses(make([]float64, 60))
	for _, p := range [][2]int{{0, 50}, {20, 0}, {-1, 50}, {50, 20}, {20, 20}} {
		if _, err := EMATrendWith(rows, p[0], p[1]); !errors.Is(err, ErrInvalidPeriod) && !errors.Is(err, ErrInvalidOption) {
			t.Errorf("periode (%d, %d): err = %v", p[0], p[1], err)
		}
	}
}

func TestEMATrendNotEnoughData(t *testing.T) {
	if _, err := EMATrend(generateCandles(40, 100)); !errors.Is(err, ErrNotEnoughData) {
		t.Errorf("err = %v, mau ErrNotEnoughData", err)
	}
}

func TestEMATrendDoesNotMutateInput(t *testing.T) {
	rows := generateCandles(60, 100)
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	before := append([]Candle(nil), rows...)

	got, err := EMATrend(rows)
	if err != nil {
		t.Fatalf("EMATrend: %v", err)
	}
	if got.AsOf != day(60) {
		t.Errorf("AsOf = %s, mau tanggal terakhir", got.AsOf)
	}
	for i := range rows {
		if rows[i] != before[i] {
			t.Fatalf("input berubah di index %d", i)
		}
	}
}

func TestEMACross(t *testing.T) {
	bull := make([]float64, 25)
	bear := make([]float64, 25)
	none := make([]float64, 25)
	for i := range bull {
		bull[i], bear[i], none[i] = 100, 100, 100
	}
	bull[23], bull[24] = 80, 120
	bear[23], bear[24] = 120, 80

	tests := []struct {
		name   string
		closes []float64
		want   CrossType
	}{
		{"bullish cross", bull, CrossBullish},
		{"bearish cross", bear, CrossBearish},
		{"none", none, CrossNone},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := EMACross(candlesFromCloses(tc.closes))
			if err != nil {
				t.Fatalf("EMACross: %v", err)
			}
			if got.CrossType != tc.want {
				t.Errorf("CrossType = %s, mau %s", got.CrossType, tc.want)
			}
			if got.EMA == nil || got.PrevEMA == nil {
				t.Fatal("EMA/PrevEMA harus terisi")
			}
		})
	}
}

func TestEMACrossMinimum(t *testing.T) {
	got, err := EMACross(generateCandles(21, 100))
	if err != nil {
		t.Fatalf("EMACross: %v", err)
	}
	if got.EMA == nil {
		t.Fatal("EMA harus terisi pada data minimum")
	}
	if got.RowsCount != 21 {
		t.Errorf("RowsCount = %d, mau 21", got.RowsCount)
	}
}

func TestEMACrossNoneWhenPriceStaysAbove(t *testing.T) {
	closes := make([]float64, 25)
	for i := range closes {
		closes[i] = 100
	}
	closes[23], closes[24] = 120, 130

	got, err := EMACross(candlesFromCloses(closes))
	if err != nil {
		t.Fatalf("EMACross: %v", err)
	}
	if got.CrossType != CrossNone {
		t.Errorf("CrossType = %s, mau NONE", got.CrossType)
	}
}

func TestEMACrossNotEnoughData(t *testing.T) {
	if _, err := EMACross(generateCandles(20, 100)); !errors.Is(err, ErrNotEnoughData) {
		t.Errorf("err = %v, mau ErrNotEnoughData", err)
	}
}
