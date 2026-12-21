package chronoscalc

import (
	"errors"
	"math"
	"testing"
)

func TestATR(t *testing.T) {
	closes := []float64{100, 102, 101, 105, 104, 108, 107, 110, 109, 112, 111, 115, 114, 117, 116, 120}
	rows := make([]Candle, len(closes))
	for i, c := range closes {
		rows[i] = Candle{
			Date:   day(i + 1),
			Pair:   "BTCIDR",
			Open:   c,
			High:   c + 1,
			Low:    c - 1,
			Close:  c,
			Volume: 1,
		}
	}

	got, err := ATR(rows, 14)
	if err != nil {
		t.Fatalf("ATR: %v", err)
	}
	if want := 3.2755102040816326; math.Abs(got-want) > 1e-9 {
		t.Errorf("ATR = %v, mau %v", got, want)
	}

	// generateCandles selalu memberi True Range 20 (High-Low), jadi ATR
	// datar pada 20 untuk period berapa pun.
	got, err = ATR(generateCandles(15, 100), 14)
	if err != nil {
		t.Fatalf("ATR datar: %v", err)
	}
	if got != 20 {
		t.Errorf("ATR datar = %v, mau 20", got)
	}
}

func TestATRErrors(t *testing.T) {
	if _, err := ATR(generateCandles(15, 100), 0); !errors.Is(err, ErrInvalidPeriod) {
		t.Errorf("period 0: err = %v, mau ErrInvalidPeriod", err)
	}
	// 14 candle belum cukup untuk period 14 (butuh period+1).
	if _, err := ATR(generateCandles(14, 100), 14); !errors.Is(err, ErrNotEnoughData) {
		t.Errorf("data kurang: err = %v, mau ErrNotEnoughData", err)
	}

	rows := generateCandles(15, 100)
	rows[3].Close = math.NaN()
	if _, err := ATR(rows, 14); !errors.Is(err, ErrInvalidCandle) {
		t.Errorf("NaN: err = %v, mau ErrInvalidCandle", err)
	}
}
