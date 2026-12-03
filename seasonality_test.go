package chronoscalc

import (
	"testing"
	"time"
)

func TestComputeSeasonalityFullYears(t *testing.T) {
	rows := makeDailyCandles(
		time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2022, 12, 31, 0, 0, 0, 0, time.UTC),
		seasonalityPrice,
	)

	res := ComputeSeasonality(rows)
	if res.Error != "" {
		t.Fatalf("Error: %s", res.Error)
	}
	if res.MonthsTotal != 35 {
		t.Errorf("MonthsTotal = %d, mau 35", res.MonthsTotal)
	}
	if res.YearsSpan != "2020-01 s/d 2022-12" {
		t.Errorf("YearsSpan = %q", res.YearsSpan)
	}
	if len(res.Matrix) != 12 {
		t.Fatalf("Matrix = %d baris, mau 12", len(res.Matrix))
	}

	totalN := 0
	for _, row := range res.Matrix {
		totalN += row.N
		if row.N > 0 && (row.Mean == nil || row.Median == nil || row.Winrate == nil) {
			t.Errorf("%s: Mean/Median/Winrate harus terisi", row.Bulan)
		}
	}
	if totalN != res.MonthsTotal {
		t.Errorf("total N = %d, mau %d", totalN, res.MonthsTotal)
	}
}

func TestComputeSeasonalityDropsPartialLastMonth(t *testing.T) {
	rows := makeDailyCandles(
		time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 3, 15, 0, 0, 0, 0, time.UTC),
		seasonalityPrice,
	)

	res := ComputeSeasonality(rows)
	if res.Error != "" {
		t.Fatalf("Error: %s", res.Error)
	}
	if res.MonthsTotal != 49 {
		t.Errorf("MonthsTotal = %d, mau 49", res.MonthsTotal)
	}
	if res.YearsSpan != "2020-01 s/d 2024-02" {
		t.Errorf("YearsSpan = %q, mau 2020-01 s/d 2024-02", res.YearsSpan)
	}
	// Maret 2020-2023 tetap dihitung; Maret 2024 yang partial dibuang.
	if res.Matrix[2].N != 4 {
		t.Errorf("N Maret = %d, mau 4", res.Matrix[2].N)
	}
}

func TestComputeSeasonalityKeepsMonthWithMonthEnd(t *testing.T) {
	rows := makeDailyCandles(
		time.Date(2020, 1, 15, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 2, 29, 0, 0, 0, 0, time.UTC),
		seasonalityPrice,
	)

	res := ComputeSeasonality(rows)
	if res.Error != "" {
		t.Fatalf("Error: %s", res.Error)
	}
	if res.MonthsTotal != 49 {
		t.Errorf("MonthsTotal = %d, mau 49", res.MonthsTotal)
	}
	if res.YearsSpan != "2020-01 s/d 2024-02" {
		t.Errorf("YearsSpan = %q, mau 2020-01 s/d 2024-02", res.YearsSpan)
	}
}

func TestComputeSeasonalityNotEnoughRows(t *testing.T) {
	rows := makeDailyCandles(
		time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2023, 12, 30, 0, 0, 0, 0, time.UTC),
		seasonalityPrice,
	)
	if res := ComputeSeasonality(rows); res.Error == "" {
		t.Error("harusnya error kalau data < 365 baris")
	}
}

func TestComputeSeasonalityNotEnoughMonths(t *testing.T) {
	rows := make([]Candle, 365)
	for i := range rows {
		rows[i] = Candle{Date: "2024-01-31", Close: 100}
	}
	if res := ComputeSeasonality(rows); res.Error == "" {
		t.Error("harusnya error kalau cuma ada 1 bulan")
	}
}

func TestComputeSeasonalityDoesNotMutateInput(t *testing.T) {
	rows := makeDailyCandles(
		time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2022, 12, 31, 0, 0, 0, 0, time.UTC),
		seasonalityPrice,
	)
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	before := append([]Candle(nil), rows...)

	res := ComputeSeasonality(rows)
	if res.Error != "" {
		t.Fatalf("Error: %s", res.Error)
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
			Date:   d.Format("2006-01-02"),
			Pair:   "BTCIDR",
			Open:   p,
			High:   p + 1,
			Low:    p - 1,
			Close:  p,
			Volume: 1,
		})
	}
	return rows
}

func seasonalityPrice(t time.Time) float64 {
	return 100 + float64(t.Year()-2020)*10 + float64(t.Month())
}
