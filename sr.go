package chronoscalc

import (
	"fmt"
	"math"
	"sort"
	"time"
)

// AggregateWeekly menggabungkan candle harian menjadi candle mingguan.
// Input disortir dan divalidasi dulu, jadi tidak perlu sudah terurut.
// Tanggal candle mingguan adalah hari Senin pada minggu tersebut.
func AggregateWeekly(rows []Candle) ([]Candle, error) {
	norm, err := normalize(rows)
	if err != nil {
		return nil, err
	}
	return aggregateWeekly(norm), nil
}

func aggregateWeekly(rows []Candle) []Candle {
	weekly := make([]Candle, 0, len(rows)/7+1)
	for _, r := range rows {
		monday := weekStart(r.Date)
		if len(weekly) == 0 || weekly[len(weekly)-1].Date != monday {
			c := r
			c.Date = monday
			weekly = append(weekly, c)
			continue
		}

		w := &weekly[len(weekly)-1]
		if r.High > w.High {
			w.High = r.High
		}
		if r.Low < w.Low {
			w.Low = r.Low
		}
		w.Close = r.Close
		w.Volume += r.Volume
	}
	return weekly
}

// weekStart mengembalikan tanggal Senin pada minggu tanggal date (UTC).
func weekStart(date string) string {
	t, err := time.Parse(DateLayout, date)
	if err != nil {
		return date
	}
	offset := (int(t.Weekday()) + 6) % 7 // Senin=0 ... Minggu=6
	return t.AddDate(0, 0, -offset).Format(DateLayout)
}

// SupportResistance mencari level support/resistance dari swing high/low
// mingguan.
func SupportResistance(rows []Candle, opts SROptions) (SRResult, error) {
	if math.IsNaN(opts.TolerancePct) || math.IsInf(opts.TolerancePct, 0) || opts.TolerancePct <= 0 {
		return SRResult{}, fmt.Errorf("%w: TolerancePct harus > 0 dan finite", ErrInvalidOption)
	}
	for _, o := range [...]struct {
		name  string
		value float64
	}{
		{"ClusterTolerancePct", opts.ClusterTolerancePct},
		{"MinDistancePct", opts.MinDistancePct},
	} {
		if math.IsNaN(o.value) || math.IsInf(o.value, 0) || o.value < 0 {
			return SRResult{}, fmt.Errorf("%w: %s harus >= 0 dan finite", ErrInvalidOption, o.name)
		}
	}

	opts = opts.withDefaults()
	if opts.Window < 1 || opts.MaxLevels < 1 || opts.MinWeeks < 1 {
		return SRResult{}, fmt.Errorf("%w: Window, MaxLevels, dan MinWeeks harus > 0", ErrInvalidOption)
	}

	norm, err := normalize(rows)
	if err != nil {
		return SRResult{}, err
	}

	weekly := aggregateWeekly(norm)
	if len(weekly) < opts.MinWeeks {
		return SRResult{}, fmt.Errorf("%w: butuh minimal %d minggu, tersedia %d", ErrNotEnoughData, opts.MinWeeks, len(weekly))
	}

	currentPrice := norm[len(norm)-1].Close
	window := opts.Window
	var swingHighs, swingLows []float64

	for i := window; i < len(weekly)-window; i++ {
		isHigh, isLow := true, true
		for j := 1; j <= window; j++ {
			if weekly[i].High <= weekly[i-j].High || weekly[i].High <= weekly[i+j].High {
				isHigh = false
			}
			if weekly[i].Low >= weekly[i-j].Low || weekly[i].Low >= weekly[i+j].Low {
				isLow = false
			}
		}
		if isHigh {
			swingHighs = append(swingHighs, weekly[i].High)
		}
		if isLow {
			swingLows = append(swingLows, weekly[i].Low)
		}
	}

	cluster := func(prices []float64, tolerancePct float64) []SRLevel {
		if len(prices) == 0 {
			return nil
		}

		sort.Float64s(prices)
		levels := make([]SRLevel, 0, len(prices))
		tolerance := 1.0 + tolerancePct

		var currentMin, currentMax float64
		var currentCount int
		for i, p := range prices {
			switch {
			case i == 0:
				currentMin, currentMax, currentCount = p, p, 1
			case p <= currentMin*tolerance:
				if p > currentMax {
					currentMax = p
				}
				currentCount++
			default:
				levels = append(levels, SRLevel{Price: (currentMin + currentMax) / 2, Count: currentCount})
				currentMin, currentMax, currentCount = p, p, 1
			}
		}
		if currentCount > 0 {
			levels = append(levels, SRLevel{Price: (currentMin + currentMax) / 2, Count: currentCount})
		}
		return levels
	}

	minDistance := currentPrice * opts.MinDistancePct
	resistances := make([]SRLevel, 0)
	supports := make([]SRLevel, 0)

	for _, r := range cluster(swingHighs, opts.ClusterTolerancePct) {
		if r.Price > currentPrice+minDistance {
			resistances = append(resistances, r)
		}
	}
	for _, s := range cluster(swingLows, opts.ClusterTolerancePct) {
		if s.Price < currentPrice-minDistance {
			supports = append(supports, s)
		}
	}

	// Resistance ascending (terdekat di atas lebih dulu),
	// support descending (terdekat di bawah lebih dulu).
	sort.Slice(resistances, func(i, j int) bool { return resistances[i].Price < resistances[j].Price })
	sort.Slice(supports, func(i, j int) bool { return supports[i].Price > supports[j].Price })

	if len(resistances) > opts.MaxLevels {
		resistances = resistances[:opts.MaxLevels]
	}
	if len(supports) > opts.MaxLevels {
		supports = supports[:opts.MaxLevels]
	}

	return SRResult{
		CurrentPrice: currentPrice,
		Resistances:  resistances,
		Supports:     supports,
		WeeksCount:   len(weekly),
	}, nil
}
