package chronoscalc

import (
	"cmp"
	"fmt"
	"math"
	"slices"
)

// DateLayout adalah format tanggal yang diterima Candle.
const DateLayout = "2006-01-02"

// Candle adalah satu baris OHLCV harian. Date memakai format "YYYY-MM-DD"
// (UTC), sehingga urutan string-nya sama dengan urutan kronologis.
type Candle struct {
	Date   string  `json:"date"`
	Pair   string  `json:"pair"`
	Open   float64 `json:"open"`
	High   float64 `json:"high"`
	Low    float64 `json:"low"`
	Close  float64 `json:"close"`
	Volume float64 `json:"volume"`
}

// normalize memvalidasi rows dan memastikan terurut naik tanpa duplikat
// tanggal (baris terakhir menang). Input milik caller tidak pernah diubah.
//
// Kalau rows sudah terurut ketat, slice caller dikembalikan apa adanya
// supaya tidak ada copy yang percuma. Semua consumer internal hanya membaca
// hasilnya, jadi pemanggil normalize tidak boleh memutasi slice hasil.
func normalize(rows []Candle) ([]Candle, error) {
	if len(rows) == 0 {
		return nil, ErrNoData
	}

	sorted := true
	for i, c := range rows {
		if err := validateCandle(c); err != nil {
			return nil, fmt.Errorf("%w: baris %d: %v", ErrInvalidCandle, i, err)
		}
		if i > 0 && c.Date <= rows[i-1].Date {
			sorted = false
		}
	}
	if sorted {
		return rows, nil
	}

	out := make([]Candle, len(rows))
	copy(out, rows)
	slices.SortStableFunc(out, func(a, b Candle) int {
		return cmp.Compare(a.Date, b.Date)
	})

	dedup := out[:0]
	for _, c := range out {
		if len(dedup) > 0 && dedup[len(dedup)-1].Date == c.Date {
			dedup[len(dedup)-1] = c
			continue
		}
		dedup = append(dedup, c)
	}
	return dedup, nil
}

func validateCandle(c Candle) error {
	if !validDate(c.Date) {
		return fmt.Errorf("tanggal %q harus berformat %s", c.Date, DateLayout)
	}

	values := [...]struct {
		name  string
		value float64
	}{
		{"open", c.Open},
		{"high", c.High},
		{"low", c.Low},
		{"close", c.Close},
		{"volume", c.Volume},
	}
	for _, v := range values {
		if !isFinite(v.value) {
			return fmt.Errorf("%s bukan angka finite", v.name)
		}
	}
	if c.Open <= 0 || c.High <= 0 || c.Low <= 0 || c.Close <= 0 {
		return fmt.Errorf("open/high/low/close harus > 0")
	}
	if c.Volume < 0 {
		return fmt.Errorf("volume tidak boleh negatif")
	}
	if c.High < c.Open || c.High < c.Close {
		return fmt.Errorf("high %v lebih rendah dari open/close", c.High)
	}
	if c.Low > c.Open || c.Low > c.Close {
		return fmt.Errorf("low %v lebih tinggi dari open/close", c.Low)
	}
	return nil
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// validDate memeriksa format YYYY-MM-DD secara manual. Hasilnya sama dengan
// time.Parse(DateLayout, s), tetapi tanpa biaya parsing per candle.
func validDate(s string) bool {
	y, m, d, ok := dateParts(s)
	return ok && m >= 1 && m <= 12 && d >= 1 && d <= daysInMonth(y, m)
}

// dateParts memecah "YYYY-MM-DD" menjadi tahun, bulan, dan hari. ok bernilai
// false kalau panjang, separator, atau digit tidak sesuai format. Rentang
// nilai (mis. bulan 13) tidak diperiksa di sini.
func dateParts(s string) (y, m, d int, ok bool) {
	if len(s) != 10 || s[4] != '-' || s[7] != '-' {
		return 0, 0, 0, false
	}
	var okY, okM, okD bool
	y, okY = digits(s, 0, 4)
	m, okM = digits(s, 5, 7)
	d, okD = digits(s, 8, 10)
	return y, m, d, okY && okM && okD
}

func digits(s string, lo, hi int) (int, bool) {
	n := 0
	for i := lo; i < hi; i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	return n, true
}

func daysInMonth(year, month int) int {
	switch month {
	case 1, 3, 5, 7, 8, 10, 12:
		return 31
	case 4, 6, 9, 11:
		return 30
	case 2:
		if isLeapYear(year) {
			return 29
		}
		return 28
	}
	return 0
}

func isLeapYear(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}

func ptr(v float64) *float64 { return &v }
