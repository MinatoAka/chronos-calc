package chronoscalc

import (
	"testing"
	"time"
)

func TestCalculateSMANotEnoughData(t *testing.T) {
	closes := []float64{1, 2, 3}
	if CalculateSMA(closes, 20) != nil {
		t.Error("harusnya nil kalau data kurang")
	}
}

func TestCalculateSMAInvalidPeriod(t *testing.T) {
	closes := []float64{1, 2, 3}
	for _, period := range []int{0, -1, 4} {
		if got := CalculateSMA(closes, period); got != nil {
			t.Errorf("period %d: expected nil, got %v", period, *got)
		}
	}
}

func TestCalculateSMA(t *testing.T) {
	closes := []float64{1, 2, 3, 4, 5}
	sma := CalculateSMA(closes, 5)
	if sma == nil || *sma != 3.0 {
		t.Errorf("SMA = %v, mau 3.0", sma)
	}
}

func TestComputeTrend(t *testing.T) {
	var rows []Candle
	for i := 1; i <= 250; i++ {
		rows = append(rows, Candle{
			Date:  dateAdd(i),
			Pair:  "BTCIDR",
			Close: float64(100 + i),
		})
	}

	trend := ComputeTrend(rows)
	if trend.Error != "" {
		t.Fatalf("Error: %s", trend.Error)
	}
	if trend.RowsCount != 250 {
		t.Errorf("RowsCount = %d, mau 250", trend.RowsCount)
	}
	if trend.AsOf != dateAdd(250) || trend.Close != 350 {
		t.Errorf("metadata = (%s, %v), mau (%s, 350)", trend.AsOf, trend.Close, dateAdd(250))
	}
	if trend.SMA20 == nil || *trend.SMA20 != 340.5 {
		t.Errorf("SMA20 = %v, mau 340.5", trend.SMA20)
	}
	if trend.SMA50 == nil || *trend.SMA50 != 325.5 {
		t.Errorf("SMA50 = %v, mau 325.5", trend.SMA50)
	}
	if trend.SMA200 == nil || *trend.SMA200 != 250.5 {
		t.Errorf("SMA200 = %v, mau 250.5", trend.SMA200)
	}
}

func TestComputeTrendSortsAndDoesNotMutate(t *testing.T) {
	rows := []Candle{
		{Date: dateAdd(3), Pair: "BTCIDR", Close: 103},
		{Date: dateAdd(1), Pair: "BTCIDR", Close: 101},
		{Date: dateAdd(2), Pair: "BTCIDR", Close: 102},
	}
	before := append([]Candle(nil), rows...)

	trend := ComputeTrend(rows)
	if trend.Error != "" {
		t.Fatalf("Error: %s", trend.Error)
	}
	if trend.AsOf != dateAdd(3) || trend.Close != 103 {
		t.Errorf("metadata = (%s, %v), mau (%s, 103)", trend.AsOf, trend.Close, dateAdd(3))
	}
	for i := range rows {
		if rows[i] != before[i] {
			t.Fatalf("input berubah di index %d", i)
		}
	}
}

func TestComputeTrendNotEnoughData(t *testing.T) {
	rows := []Candle{{Date: dateAdd(1), Close: 100}}
	if res := ComputeTrend(rows); res.Error == "" {
		t.Error("harusnya error kalau data < 2")
	}
}

// helper: generate tanggal "YYYY-MM-DD" dari index hari
func dateAdd(day int) string {
	return time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, day-1).Format("2006-01-02")
}
