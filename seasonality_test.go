package chronoscalc

import (
	"errors"
	"math"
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

// TestSeasonalityValues mengunci angka Mean, Median, Winrate, dan N dengan
// return bulanan yang sudah diketahui persis. Test lain hanya mengecek jumlah
// baris, jadi regresi di mean/median/winrate tidak akan ketahuan tanpa ini.
func TestSeasonalityValues(t *testing.T) {
	const (
		start = 2020
		end   = 2022
	)
	// Return khusus per bulan; bulan lain flat (0%).
	returns := map[string]float64{
		"2020-02": 0.10,
		"2021-02": 0.20,
		"2022-02": -0.30,
	}

	// Close akhir tiap bulan dihitung kumulatif dari return di atas.
	monthlyClose := make(map[string]float64)
	price := 100.0
	for y := start; y <= end; y++ {
		for m := time.January; m <= time.December; m++ {
			key := time.Date(y, m, 1, 0, 0, 0, 0, time.UTC).Format("2006-01")
			if r, ok := returns[key]; ok {
				price *= 1 + r
			}
			monthlyClose[key] = price
		}
	}

	var rows []Candle
	for d := time.Date(start, 1, 1, 0, 0, 0, 0, time.UTC); d.Year() <= end; d = d.AddDate(0, 0, 1) {
		p := monthlyClose[d.Format("2006-01")]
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

	res, err := Seasonality(rows)
	if err != nil {
		t.Fatalf("Seasonality: %v", err)
	}
	if res.MonthsTotal != 35 {
		t.Errorf("MonthsTotal = %d, mau 35", res.MonthsTotal)
	}

	feb := res.Matrix[1] // Feb
	if feb.N != 3 {
		t.Fatalf("Feb.N = %d, mau 3", feb.N)
	}
	if math.Abs(*feb.Mean-0) > 1e-12 {
		t.Errorf("Feb.Mean = %v, mau 0", *feb.Mean)
	}
	if math.Abs(*feb.Median-0.10) > 1e-12 {
		t.Errorf("Feb.Median = %v, mau 0.10", *feb.Median)
	}
	if math.Abs(*feb.Winrate-2.0/3.0) > 1e-12 {
		t.Errorf("Feb.Winrate = %v, mau 2/3", *feb.Winrate)
	}

	mar := res.Matrix[2] // Mar
	if mar.N != 3 {
		t.Fatalf("Mar.N = %d, mau 3", mar.N)
	}
	if math.Abs(*mar.Mean) > 1e-12 || math.Abs(*mar.Median) > 1e-12 {
		t.Errorf("Mar.Mean/Median = %v/%v, mau 0/0", *mar.Mean, *mar.Median)
	}
	if *mar.Winrate != 0 {
		t.Errorf("Mar.Winrate = %v, mau 0 (return 0 bukan win)", *mar.Winrate)
	}

	jan := res.Matrix[0] // Jan: return 2021 & 2022, keduanya 0%
	if jan.N != 2 {
		t.Fatalf("Jan.N = %d, mau 2", jan.N)
	}
	if *jan.Winrate != 0 {
		t.Errorf("Jan.Winrate = %v, mau 0", *jan.Winrate)
	}
}

// TestSeasonalitySkipsMissingMonth memastikan return yang melompati bulan
// hilang tidak ikut dihitung sebagai return bulan setelahnya.
func TestSeasonalitySkipsMissingMonth(t *testing.T) {
	const (
		start = 2020
		end   = 2021
	)
	// Return tiap bulan: Feb +10%, Mar -5%, sisanya flat.
	returns := map[string]float64{
		"2020-02": 0.10, "2020-03": -0.05,
		"2021-02": 0.10, "2021-03": -0.05,
	}
	// Simulasi pair sepi: seluruh candle Februari 2021 tidak ada.
	missing := map[string]bool{"2021-02": true}

	monthlyClose := make(map[string]float64)
	price := 100.0
	for y := start; y <= end; y++ {
		for m := time.January; m <= time.December; m++ {
			key := time.Date(y, m, 1, 0, 0, 0, 0, time.UTC).Format("2006-01")
			if r, ok := returns[key]; ok {
				price *= 1 + r
			}
			monthlyClose[key] = price
		}
	}

	var rows []Candle
	for d := time.Date(start, 1, 1, 0, 0, 0, 0, time.UTC); d.Year() <= end; d = d.AddDate(0, 0, 1) {
		key := d.Format("2006-01")
		if missing[key] {
			continue
		}
		p := monthlyClose[key]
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

	res, err := Seasonality(rows)
	if err != nil {
		t.Fatalf("Seasonality: %v", err)
	}
	// 23 bulan punya data, tapi Jan 2021 -> Mar 2021 tidak berurutan,
	// jadi return yang dihitung cuma 21.
	if res.MonthsTotal != 21 {
		t.Errorf("MonthsTotal = %d, mau 21", res.MonthsTotal)
	}
	if res.ToMonth != "2021-12" {
		t.Errorf("ToMonth = %q, mau 2021-12", res.ToMonth)
	}

	mar := res.Matrix[2]
	if mar.N != 1 {
		t.Errorf("Mar.N = %d, mau 1 (return 2 bulan tidak boleh masuk)", mar.N)
	}
	if math.Abs(*mar.Mean+0.05) > 1e-12 {
		t.Errorf("Mar.Mean = %v, mau -0.05", *mar.Mean)
	}
	if feb := res.Matrix[1]; feb.N != 1 || math.Abs(*feb.Mean-0.10) > 1e-12 {
		t.Errorf("Feb = n %d mean %v, mau n 1 mean 0.10", feb.N, *feb.Mean)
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

// TestSeasonalityAllMonthsDisconnected memastikan data yang semua bulannya
// terpisah (tidak ada dua bulan berurutan) dianggap tidak cukup, bukan
// mengembalikan hasil kosong.
func TestSeasonalityAllMonthsDisconnected(t *testing.T) {
	// Hanya bulan ganjil: setiap bulan selalu didahului bulan yang hilang.
	months := []time.Month{
		time.January, time.March, time.May,
		time.July, time.September, time.November,
	}
	var rows []Candle
	for y := 2020; y <= 2022; y++ {
		for _, m := range months {
			last := time.Date(y, m+1, 0, 0, 0, 0, 0, time.UTC).Day()
			for d := 1; d <= last; d++ {
				rows = append(rows, Candle{
					Date:   time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Format(DateLayout),
					Pair:   "BTCIDR",
					Open:   100,
					High:   100,
					Low:    100,
					Close:  100,
					Volume: 1,
				})
			}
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
