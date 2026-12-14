package chronoscalc

import (
	"errors"
	"reflect"
	"testing"
)

func TestAggregateMonthly(t *testing.T) {
	rows := []Candle{
		{Date: "2024-01-30", Pair: "BTCIDR", Open: 100, High: 110, Low: 95, Close: 105, Volume: 10},
		{Date: "2024-01-31", Pair: "BTCIDR", Open: 105, High: 120, Low: 100, Close: 115, Volume: 20},
		{Date: "2024-02-01", Pair: "BTCIDR", Open: 115, High: 125, Low: 110, Close: 120, Volume: 15},
		{Date: "2024-02-29", Pair: "BTCIDR", Open: 120, High: 130, Low: 112, Close: 128, Volume: 5},
	}

	monthly, err := AggregateMonthly(rows)
	if err != nil {
		t.Fatalf("AggregateMonthly: %v", err)
	}
	want := []Candle{
		{Date: "2024-01-01", Pair: "BTCIDR", Open: 100, High: 120, Low: 95, Close: 115, Volume: 30},
		{Date: "2024-02-01", Pair: "BTCIDR", Open: 115, High: 130, Low: 110, Close: 128, Volume: 20},
	}
	if !reflect.DeepEqual(monthly, want) {
		t.Errorf("AggregateMonthly = %+v, mau %+v", monthly, want)
	}
}

func TestAggregateMonthlySortsInputAndPartialMonth(t *testing.T) {
	// Input tidak terurut; bulan terakhir belum selesai harus tetap muncul
	// sebagai candle parsial bertanggal hari pertama bulan itu.
	rows := []Candle{
		{Date: "2024-03-15", Open: 115, High: 125, Low: 110, Close: 120, Volume: 15},
		{Date: "2024-01-02", Open: 105, High: 120, Low: 100, Close: 115, Volume: 20},
		{Date: "2024-01-01", Open: 100, High: 110, Low: 95, Close: 105, Volume: 10},
	}

	monthly, err := AggregateMonthly(rows)
	if err != nil {
		t.Fatalf("AggregateMonthly: %v", err)
	}
	if len(monthly) != 2 {
		t.Fatalf("harusnya 2 bulan, dapat %d: %+v", len(monthly), monthly)
	}
	if monthly[0].Date != "2024-01-01" || monthly[0].Open != 100 || monthly[0].Close != 115 || monthly[0].Volume != 30 {
		t.Errorf("bulan 1 = %+v", monthly[0])
	}
	if monthly[1].Date != "2024-03-01" || monthly[1].Close != 120 {
		t.Errorf("bulan parsial = %+v, mau tanggal 2024-03-01", monthly[1])
	}
}

func TestAggregateYearly(t *testing.T) {
	rows := []Candle{
		{Date: "2023-12-31", Pair: "BTCIDR", Open: 100, High: 110, Low: 95, Close: 105, Volume: 10},
		{Date: "2024-01-01", Pair: "BTCIDR", Open: 105, High: 120, Low: 100, Close: 115, Volume: 20},
		{Date: "2024-06-15", Pair: "BTCIDR", Open: 115, High: 125, Low: 112, Close: 118, Volume: 15},
		{Date: "2024-12-31", Pair: "BTCIDR", Open: 118, High: 130, Low: 116, Close: 128, Volume: 5},
	}

	yearly, err := AggregateYearly(rows)
	if err != nil {
		t.Fatalf("AggregateYearly: %v", err)
	}
	want := []Candle{
		{Date: "2023-01-01", Pair: "BTCIDR", Open: 100, High: 110, Low: 95, Close: 105, Volume: 10},
		{Date: "2024-01-01", Pair: "BTCIDR", Open: 105, High: 130, Low: 100, Close: 128, Volume: 40},
	}
	if !reflect.DeepEqual(yearly, want) {
		t.Errorf("AggregateYearly = %+v, mau %+v", yearly, want)
	}
}

func TestAggregateMonthlyYearlyErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		fn   func([]Candle) ([]Candle, error)
	}{
		{"Monthly", AggregateMonthly},
		{"Yearly", AggregateYearly},
	} {
		t.Run(tc.name+"Empty", func(t *testing.T) {
			if _, err := tc.fn(nil); !errors.Is(err, ErrNoData) {
				t.Errorf("err = %v, mau ErrNoData", err)
			}
		})
		t.Run(tc.name+"InvalidCandle", func(t *testing.T) {
			rows := []Candle{{Date: "2024-13-01", Open: 1, High: 1, Low: 1, Close: 1}}
			if _, err := tc.fn(rows); !errors.Is(err, ErrInvalidCandle) {
				t.Errorf("err = %v, mau ErrInvalidCandle", err)
			}
		})
	}
}

func TestAggregateMonthlyDoesNotMutateInput(t *testing.T) {
	rows := []Candle{
		{Date: "2024-02-01", Open: 115, High: 125, Low: 110, Close: 120, Volume: 15},
		{Date: "2024-01-01", Open: 100, High: 110, Low: 95, Close: 105, Volume: 10},
	}
	before := append([]Candle(nil), rows...)

	if _, err := AggregateMonthly(rows); err != nil {
		t.Fatalf("AggregateMonthly: %v", err)
	}
	if !reflect.DeepEqual(rows, before) {
		t.Fatalf("input berubah:\nbefore=%+v\nafter =%+v", before, rows)
	}
}
