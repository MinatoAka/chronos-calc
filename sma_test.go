package chronoscalc

import (
	"errors"
	"testing"
)

func TestSMATrend(t *testing.T) {
	closes := make([]float64, 250)
	for i := range closes {
		closes[i] = float64(101 + i)
	}
	rows := candlesFromCloses(closes)

	got, err := SMATrend(rows)
	if err != nil {
		t.Fatalf("SMATrend: %v", err)
	}
	if got.RowsCount != 250 {
		t.Errorf("RowsCount = %d, mau 250", got.RowsCount)
	}
	if got.AsOf != day(250) || got.Close != 350 {
		t.Errorf("metadata = (%s, %v), mau (%s, 350)", got.AsOf, got.Close, day(250))
	}
	if got.SMA20 == nil || *got.SMA20 != 340.5 {
		t.Errorf("SMA20 = %v, mau 340.5", got.SMA20)
	}
	if got.SMA50 == nil || *got.SMA50 != 325.5 {
		t.Errorf("SMA50 = %v, mau 325.5", got.SMA50)
	}
	if got.SMA200 == nil || *got.SMA200 != 250.5 {
		t.Errorf("SMA200 = %v, mau 250.5", got.SMA200)
	}
}

func TestSMATrendShortDataLeavesNil(t *testing.T) {
	got, err := SMATrend(candlesFromCloses([]float64{100, 101, 102}))
	if err != nil {
		t.Fatalf("SMATrend: %v", err)
	}
	if got.SMA20 != nil || got.SMA50 != nil || got.SMA200 != nil {
		t.Error("SMA yang datanya kurang harus nil")
	}
}

func TestSMATrendSortsAndDoesNotMutate(t *testing.T) {
	rows := []Candle{
		{Date: day(3), Pair: "BTCIDR", Open: 103, High: 103, Low: 103, Close: 103, Volume: 1},
		{Date: day(1), Pair: "BTCIDR", Open: 101, High: 101, Low: 101, Close: 101, Volume: 1},
		{Date: day(2), Pair: "BTCIDR", Open: 102, High: 102, Low: 102, Close: 102, Volume: 1},
	}
	before := append([]Candle(nil), rows...)

	got, err := SMATrend(rows)
	if err != nil {
		t.Fatalf("SMATrend: %v", err)
	}
	if got.AsOf != day(3) || got.Close != 103 {
		t.Errorf("metadata = (%s, %v), mau (%s, 103)", got.AsOf, got.Close, day(3))
	}
	for i := range rows {
		if rows[i] != before[i] {
			t.Fatalf("input berubah di index %d", i)
		}
	}
}

func TestSMATrendNotEnoughData(t *testing.T) {
	if _, err := SMATrend(nil); !errors.Is(err, ErrNoData) {
		t.Errorf("nil: err = %v, mau ErrNoData", err)
	}
	one := []Candle{{Date: day(1), Open: 100, High: 100, Low: 100, Close: 100}}
	if _, err := SMATrend(one); !errors.Is(err, ErrNotEnoughData) {
		t.Errorf("satu baris: err = %v, mau ErrNotEnoughData", err)
	}
}
