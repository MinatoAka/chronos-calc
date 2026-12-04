package chronoscalc

import (
	"errors"
	"testing"
	"time"
)

func TestSeasonalityFullYears(t *testing.T) {
	rows := makeDailyCandles(
		time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2022, 12, 31, 0, 0, 0, 0, time.UTC),
		seasonalityPrice,
	)

	res, err := Seasonality(rows)
	if err != nil {
		t.Fatalf("Seasonality: %v", err)
	}
	if res.MonthsTotal != 35 {
		t.Errorf("MonthsTotal = %d, mau 35", res.MonthsTotal)
	}
	if res.FromMonth != "2020-01" {
		t.Errorf("FromMonth = %q, mau 2020-01", res.FromMonth)
	}
	if res.ToMonth != "2022-12" {
		t.Errorf("ToMonth = %q, mau 2022-12", res.ToMonth)
	}
	if len(res.Matrix) != 12 {
		t.Fatalf("Matrix = %d baris, mau 12", len(res.Matrix))
	}

	totalN := 0
	for i, row := range res.Matrix {
		totalN += row.N
		if row.Month != i+1 {
			t.Errorf("Matrix[%d].Month = %d", i, row.Month)
		}
		if row.N > 0 && (row.Mean == nil || row.Median == nil || row.Winrate == nil) {
			t.Errorf("%s: Mean/Median/Winrate harus terisi", row.Name)
		}
	}
	if totalN != res.MonthsTotal {
		t.Errorf("total N = %d, mau %d", totalN, res.MonthsTotal)
	}
}

func TestSeasonalityDropsPartialLastMonth(t *testing.T) {
	rows := makeDailyCandles(
		time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 3, 15, 0, 0, 0, 0, time.UTC),
		seasonalityPrice,
	)

	res, err := Seasonality(rows)
	if err != nil {
		t.Fatalf("Seasonality: %v", err)
	}
	if res.MonthsTotal != 49 {
		t.Errorf("MonthsTotal = %d, mau 49", res.MonthsTotal)
	}
	if res.ToMonth != "2024-02" {
		t.Errorf("ToMonth = %q, mau 2024-02", res.ToMonth)
	}
	// Maret 2020-2023 tetap dihitung; Maret 2024 yang partial dibuang.
	if res.Matrix[2].N != 4 {
		t.Errorf("N Maret = %d, mau 4", res.Matrix[2].N)
	}
}

func TestSeasonalityKeepsMonthWithMonthEnd(t *testing.T) {
	rows := makeDailyCandles(
		time.Date(2020, 1, 15, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC),
		seasonalityPrice,
	)

	res, err := Seasonality(rows)
	if err != nil {
		t.Fatalf("Seasonality: %v", err)
	}
	if res.MonthsTotal != 49 {
		t.Errorf("MonthsTotal = %d, mau 49", res.MonthsTotal)
	}
	if res.ToMonth != "2024-02" {
		t.Errorf("ToMonth = %q, mau 2024-02", res.ToMonth)
	}
}

func TestSeasonalityNotEnoughRows(t *testing.T) {
	rows := makeDailyCandles(
		time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2023, 12, 30, 0, 0, 0, 0, time.UTC),
		seasonalityPrice,
	)
	if _, err := Seasonality(rows); !errors.Is(err, ErrNotEnoughData) {
		t.Errorf("err = %v, mau ErrNotEnoughData", err)
	}
}

func TestSeasonalityNotEnoughMonths(t *testing.T) {
	rows := make([]Candle, 365)
	for i := range rows {
		rows[i] = Candle{
			Date: "2024-01-31",
			Open: 100, High: 100, Low: 100, Close: 100, Volume: 1,
		}
	}
	if _, err := Seasonality(rows); !errors.Is(err, ErrNotEnoughData) {
		t.Errorf("err = %v, mau ErrNotEnoughData", err)
	}
}

func TestSeasonalityDoesNotMutateInput(t *testing.T) {
	rows := makeDailyCandles(
		time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2022, 12, 31, 0, 0, 0, 0, time.UTC),
		seasonalityPrice,
	)
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	before := append([]Candle(nil), rows...)

	if _, err := Seasonality(rows); err != nil {
		t.Fatalf("Seasonality: %v", err)
	}
	for i := range rows {
		if rows[i] != before[i] {
			t.Fatalf("input berubah di index %d", i)
		}
	}
}

func makeDailyCandles(start, end time.Time, price func(time.Time) float64) []Candle {
	var rows []Candle
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		p := price(d)
		rows = append(rows, Candle{
			Date:   d.Format(DateLayout),
			Pair:   "BTCIDR",
			Open:   p,
			High:   p,
			Low:    p,
			Close:  p,
			Volume: 1,
		})
	}
	return rows
}

func seasonalityPrice(t time.Time) float64 {
	return 100 + float64(t.Year()-2020)*10 + float64(t.Month())
}
