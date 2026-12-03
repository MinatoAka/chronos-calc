package chronoscalc

import (
	"testing"
	"time"
)

// generateCandles adalah helper buat bikin data dummy biar test rapi.
func generateCandles(count int, basePrice float64) []Candle {
	candles := make([]Candle, count)
	baseTime := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := 0; i < count; i++ {
		candles[i] = Candle{
			Date:   baseTime.AddDate(0, 0, i).Format("2006-01-02"),
			Pair:   "BTCIDR",
			Open:   basePrice,
			High:   basePrice + 10,
			Low:    basePrice - 10,
			Close:  basePrice,
			Volume: 1000,
		}
	}
	return candles
}

func TestCalculateEMA(t *testing.T) {
	// 1. Test data kurang dari period (harus return nil)
	if res := CalculateEMA([]float64{1, 2, 3}, 5); res != nil {
		t.Errorf("Expected nil untuk data < period, got %v", *res)
	}

	// 2. Test period tidak valid (harus return nil, bukan NaN/panic)
	for _, period := range []int{0, -1, 4} {
		if res := CalculateEMA([]float64{1, 2, 3}, period); res != nil {
			t.Errorf("period %d: expected nil, got %v", period, *res)
		}
	}

	// 3. Test nilai EMA eksak (closes 1..10, period 5 -> 8.0)
	closes := make([]float64, 10)
	for i := range closes {
		closes[i] = float64(i + 1)
	}
	res := CalculateEMA(closes, 5)
	if res == nil {
		t.Fatal("Expected non-nil EMA untuk data >= period")
	}
	if *res != 8.0 {
		t.Errorf("EMA = %v, mau 8.0", *res)
	}
}

func TestCalculateEMASeries(t *testing.T) {
	closes := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	series := calculateEMASeries(closes, 5)
	if len(series) != len(closes) {
		t.Fatalf("panjang series = %d, mau %d", len(series), len(closes))
	}
	want := []float64{3, 3, 3, 3, 3, 4, 5, 6, 7, 8}
	for i := range want {
		if series[i] != want[i] {
			t.Errorf("series[%d] = %v, mau %v", i, series[i], want[i])
		}
	}

	for _, period := range []int{0, -1, 11} {
		if got := calculateEMASeries(closes, period); got != nil {
			t.Errorf("period %d: expected nil series, got %v", period, got)
		}
	}
}

func TestComputeEMATrend(t *testing.T) {
	// 1. Test Error (data < 50)
	resErr := ComputeEMATrend(generateCandles(40, 100))
	if resErr.Error == "" {
		t.Error("Expected error untuk data < 50 candle")
	}

	// 2. Test BULLISH (Uptrend: harga naik terus)
	uptrend := generateCandles(50, 100)
	for i := range uptrend {
		uptrend[i].Close = float64(100 + i*2) // Naik 2 poin tiap candle
	}
	resBull := ComputeEMATrend(uptrend)
	if resBull.Error != "" || resBull.Trend != "BULLISH" {
		t.Errorf("Expected BULLISH, got %s (err: %s)", resBull.Trend, resBull.Error)
	}

	// 3. Test BEARISH (Downtrend: harga turun terus)
	downtrend := generateCandles(50, 200)
	for i := range downtrend {
		downtrend[i].Close = float64(200 - i*2) // Turun 2 poin tiap candle
	}
	resBear := ComputeEMATrend(downtrend)
	if resBear.Error != "" || resBear.Trend != "BEARISH" {
		t.Errorf("Expected BEARISH, got %s (err: %s)", resBear.Trend, resBear.Error)
	}
}

func TestComputeEMACross(t *testing.T) {
	// 1. Test Error (data < 21)
	resErr := ComputeEMACross(generateCandles(20, 100))
	if resErr.Error == "" {
		t.Error("Expected error untuk data < 21 candle")
	}

	// 2. Test BULLISH_CROSS (Kemarin Close < EMA, Hari ini Close > EMA)
	// Kita bikin 25 candle. 20 candle pertama stabil di harga 100 (biar EMA20 ~100).
	candlesBull := generateCandles(25, 100)
	// Candle ke-24 (index 23 / prev): banting harga ke 80 (di bawah EMA)
	candlesBull[23].Close = 80
	// Candle ke-25 (index 24 / last): pump harga ke 120 (di atas EMA)
	candlesBull[24].Close = 120

	resBullCross := ComputeEMACross(candlesBull)
	if resBullCross.Error != "" || resBullCross.CrossType != "BULLISH_CROSS" {
		t.Errorf("Expected BULLISH_CROSS, got %s (err: %s)", resBullCross.CrossType, resBullCross.Error)
	}

	// 3. Test BEARISH_CROSS (Kemarin Close > EMA, Hari ini Close < EMA)
	candlesBear := generateCandles(25, 100)
	// Candle ke-24 (prev): pump harga ke 120 (di atas EMA)
	candlesBear[23].Close = 120
	// Candle ke-25 (last): banting harga ke 80 (di bawah EMA)
	candlesBear[24].Close = 80

	resBearCross := ComputeEMACross(candlesBear)
	if resBearCross.Error != "" || resBearCross.CrossType != "BEARISH_CROSS" {
		t.Errorf("Expected BEARISH_CROSS, got %s (err: %s)", resBearCross.CrossType, resBearCross.Error)
	}

	// 4. Test NONE (Tidak ada cross, harga stabil di sekitar EMA)
	candlesNone := generateCandles(25, 100)
	// Biarkan 2 candle terakhir tetap di 100 (sama dengan EMA)
	resNone := ComputeEMACross(candlesNone)
	if resNone.Error != "" || resNone.CrossType != "NONE" {
		t.Errorf("Expected NONE, got %s (err: %s)", resNone.CrossType, resNone.Error)
	}
}

func TestComputeEMATrendDoesNotMutateInput(t *testing.T) {
	rows := generateCandles(60, 100)
	// Balik urutan supaya fungsi harus sort internal.
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	before := append([]Candle(nil), rows...)

	res := ComputeEMATrend(rows)
	if res.Error != "" {
		t.Fatalf("Error: %s", res.Error)
	}
	if res.AsOf != generateCandles(60, 100)[59].Date {
		t.Errorf("AsOf = %q, mau tanggal terakhir", res.AsOf)
	}
	for i := range rows {
		if rows[i] != before[i] {
			t.Fatalf("input berubah di index %d", i)
		}
	}
}

func TestComputeEMACrossMinimum(t *testing.T) {
	res := ComputeEMACross(generateCandles(21, 100))
	if res.Error != "" {
		t.Fatalf("Error: %s", res.Error)
	}
	if res.EMA20 == nil {
		t.Fatal("EMA20 harus terisi")
	}
}

func TestComputeEMACrossNoneWhenPriceStaysAbove(t *testing.T) {
	rows := generateCandles(25, 100)
	rows[23].Close = 120
	rows[24].Close = 130

	res := ComputeEMACross(rows)
	if res.Error != "" {
		t.Fatalf("Error: %s", res.Error)
	}
	if res.CrossType != "NONE" {
		t.Errorf("CrossType = %s, mau NONE", res.CrossType)
	}
}
