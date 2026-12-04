package chronoscalc

import (
	"fmt"
	"math"
	"sort"
	"time"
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

// normalize menyalin, memvalidasi, menyortir, dan membuang tanggal duplikat.
// Kalau ada beberapa candle dengan Date sama, yang terakhir di input menang.
func normalize(rows []Candle) ([]Candle, error) {
	if len(rows) == 0 {
		return nil, ErrNoData
	}

	out := make([]Candle, len(rows))
	copy(out, rows)
	for i, c := range out {
		if err := validateCandle(c); err != nil {
			return nil, fmt.Errorf("%w: baris %d: %v", ErrInvalidCandle, i, err)
		}
	}

	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Date < out[j].Date
	})

	dedup := out[:0]
	for i, c := range out {
		if i > 0 && c.Date == out[i-1].Date {
			dedup[len(dedup)-1] = c
			continue
		}
		dedup = append(dedup, c)
	}
	return dedup, nil
}

func validateCandle(c Candle) error {
	if _, err := time.Parse(DateLayout, c.Date); err != nil {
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
		if math.IsNaN(v.value) || math.IsInf(v.value, 0) {
			return fmt.Errorf("%s bukan angka finite", v.name)
		}
	}
	if c.Open <= 0 || c.High <= 0 || c.Low <= 0 || c.Close <= 0 {
		return fmt.Errorf("open/high/low/close harus > 0")
	}
	if c.Volume < 0 {
		return fmt.Errorf("volume tidak boleh negatif")
	}
	if c.High < math.Max(c.Open, c.Close) {
		return fmt.Errorf("high %v lebih rendah dari open/close", c.High)
	}
	if c.Low > math.Min(c.Open, c.Close) {
		return fmt.Errorf("low %v lebih tinggi dari open/close", c.Low)
	}
	if c.High < c.Low {
		return fmt.Errorf("high %v lebih rendah dari low %v", c.High, c.Low)
	}
	return nil
}

func closesOf(rows []Candle) []float64 {
	closes := make([]float64, len(rows))
	for i, r := range rows {
		closes[i] = r.Close
	}
	return closes
}

func ptr(v float64) *float64 { return &v }
