package chronoscalc

import (
	"errors"
	"math"
	"testing"
)

func validCandle() Candle {
	return Candle{
		Date:   "2024-01-01",
		Pair:   "BTCIDR",
		Open:   100,
		High:   110,
		Low:    90,
		Close:  105,
		Volume: 1,
	}
}

func TestNormalizeSortsAndDedupes(t *testing.T) {
	// Baris terakhir untuk tanggal yang sama harus menang.
	rows := []Candle{
		{Date: "2024-01-02", Open: 102, High: 102, Low: 102, Close: 102, Volume: 1},
		{Date: "2024-01-01", Open: 101, High: 101, Low: 101, Close: 101, Volume: 1},
		{Date: "2024-01-01", Open: 111, High: 111, Low: 111, Close: 111, Volume: 2},
		{Date: "2024-01-03", Open: 103, High: 103, Low: 103, Close: 103, Volume: 1},
	}

	got, err := normalize(rows)
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("len = %d, mau 3", len(got))
	}
	for i := 1; i < len(got); i++ {
		if got[i].Date < got[i-1].Date {
			t.Fatalf("hasil tidak terurut di index %d", i)
		}
	}
	if got[0].Close != 111 {
		t.Errorf("duplikat tanggal: Close = %v, mau 111 (baris terakhir menang)", got[0].Close)
	}
}

func TestNormalizeEmpty(t *testing.T) {
	if _, err := normalize(nil); !errors.Is(err, ErrNoData) {
		t.Errorf("err = %v, mau ErrNoData", err)
	}
}

func TestValidateCandleRejectsInvalid(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Candle)
	}{
		{"tanggal kosong", func(c *Candle) { c.Date = "" }},
		{"tanggal invalid", func(c *Candle) { c.Date = "2024-13-40" }},
		{"open NaN", func(c *Candle) { c.Open = math.NaN() }},
		{"high Inf", func(c *Candle) { c.High = math.Inf(1) }},
		{"low -Inf", func(c *Candle) { c.Low = math.Inf(-1) }},
		{"volume NaN", func(c *Candle) { c.Volume = math.NaN() }},
		{"close nol", func(c *Candle) { c.Close = 0 }},
		{"harga negatif", func(c *Candle) { c.Open = -1 }},
		{"volume negatif", func(c *Candle) { c.Volume = -1 }},
		{"high di bawah close", func(c *Candle) { c.High = 104 }},
		{"low di atas close", func(c *Candle) { c.Low = 106 }},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := validCandle()
			tc.mutate(&c)
			if _, err := normalize([]Candle{c}); !errors.Is(err, ErrInvalidCandle) {
				t.Errorf("err = %v, mau ErrInvalidCandle", err)
			}
		})
	}
}

func TestValidateCandleAcceptsVolumeZero(t *testing.T) {
	c := validCandle()
	c.Volume = 0
	if _, err := normalize([]Candle{c}); err != nil {
		t.Errorf("volume 0 harus diterima: %v", err)
	}
}
