package chronoscalc

import (
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"
)

func TestAggregateToWeekly(t *testing.T) {
	rows := []Candle{
		{Date: "2024-01-01", Open: 100, High: 110, Low: 95, Close: 105, Volume: 10},
		{Date: "2024-01-02", Open: 105, High: 120, Low: 100, Close: 115, Volume: 20},
		{Date: "2024-01-08", Open: 115, High: 125, Low: 110, Close: 120, Volume: 15},
	}
	weekly := AggregateToWeekly(rows)
	if len(weekly) != 2 {
		t.Fatalf("harusnya 2 minggu, dapat %d", len(weekly))
	}
	if weekly[0].High != 120 {
		t.Errorf("High minggu 1 = %v, mau 120", weekly[0].High)
	}
	if weekly[0].Low != 95 {
		t.Errorf("Low minggu 1 = %v, mau 95", weekly[0].Low)
	}
	if weekly[0].Volume != 30 {
		t.Errorf("Volume minggu 1 = %v, mau 30", weekly[0].Volume)
	}
}

func TestAggregateToWeeklyOpenClose(t *testing.T) {
	rows := []Candle{
		{Date: "2024-01-01", Pair: "BTCIDR", Open: 100, High: 110, Low: 95, Close: 105, Volume: 10},
		{Date: "2024-01-02", Pair: "BTCIDR", Open: 105, High: 120, Low: 100, Close: 115, Volume: 20},
		{Date: "2024-01-08", Pair: "BTCIDR", Open: 115, High: 125, Low: 110, Close: 120, Volume: 15},
	}

	weekly := AggregateToWeekly(rows)
	if len(weekly) != 2 {
		t.Fatalf("harusnya 2 minggu, dapat %d", len(weekly))
	}
	if weekly[0].Date != "2024-01-01" || weekly[0].Open != 100 || weekly[0].Close != 115 {
		t.Errorf("minggu 1 = %+v", weekly[0])
	}
	if weekly[1].Date != "2024-01-08" || weekly[1].Open != 115 || weekly[1].Close != 120 {
		t.Errorf("minggu 2 = %+v", weekly[1])
	}
	if weekly[0].Pair != "BTCIDR" {
		t.Errorf("Pair minggu 1 = %q", weekly[0].Pair)
	}
}

func TestComputeSRNotEnoughData(t *testing.T) {
	rows := []Candle{{Date: "2024-01-01", Close: 100}}
	result := ComputeSupportResistance(rows, 0.005)
	if result.Error == "" {
		t.Error("harusnya error kalau data kurang")
	}
}

func TestComputeSupportResistanceInvalidTolerance(t *testing.T) {
	rows := makeWeeklyCandles(20, swingPattern)
	for _, tolerance := range []float64{0, -0.01, math.NaN(), math.Inf(1), math.Inf(-1)} {
		res := ComputeSupportResistance(rows, tolerance)
		if res.Error == "" {
			t.Errorf("tolerance %v: harusnya error", tolerance)
		}
	}
}

func TestComputeSupportResistanceNotEnoughWeeks(t *testing.T) {
	rows := makeWeeklyCandles(9, swingPattern)
	if res := ComputeSupportResistance(rows, 0.01); res.Error == "" {
		t.Error("harusnya error kalau data mingguan < 10")
	}
}

func TestComputeSupportResistanceLevels(t *testing.T) {
	rows := makeWeeklyCandles(20, swingPattern)

	res := ComputeSupportResistance(rows, 0.01)
	if res.Error != "" {
		t.Fatalf("Error: %s", res.Error)
	}
	if res.CurrentPrice != 100 {
		t.Errorf("CurrentPrice = %v, mau 100", res.CurrentPrice)
	}
	if len(res.Resistances) != 1 {
		t.Fatalf("Resistances = %d level, mau 1", len(res.Resistances))
	}
	if res.Resistances[0].Price != 120 || res.Resistances[0].Count != 3 {
		t.Errorf("Resistance = %+v, mau {120 3}", res.Resistances[0])
	}
	if len(res.Supports) != 1 {
		t.Fatalf("Supports = %d level, mau 1", len(res.Supports))
	}
	if res.Supports[0].Price != 80 || res.Supports[0].Count != 3 {
		t.Errorf("Support = %+v, mau {80 3}", res.Supports[0])
	}
}

func TestComputeSupportResistanceEmptyLevelsJSON(t *testing.T) {
	rows := makeWeeklyCandles(20, func(int) (float64, float64, float64, float64) {
		return 100, 100, 100, 100
	})

	res := ComputeSupportResistance(rows, 0.01)
	if res.Error != "" {
		t.Fatalf("Error: %s", res.Error)
	}
	if res.Resistances == nil || res.Supports == nil {
		t.Fatal("Resistances/Supports harus slice kosong, bukan nil")
	}
	if len(res.Resistances) != 0 || len(res.Supports) != 0 {
		t.Fatalf("level = (%d, %d), mau (0, 0)", len(res.Resistances), len(res.Supports))
	}

	data, err := json.Marshal(res)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	got := string(data)
	if !strings.Contains(got, `"resistances":[]`) || !strings.Contains(got, `"supports":[]`) {
		t.Errorf("JSON level kosong harus [], dapat %s", got)
	}
}

// makeWeeklyCandles — bikin data harian dari pola per minggu.
func makeWeeklyCandles(weeks int, weekFn func(week int) (open, high, low, close float64)) []Candle {
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC) // Senin
	rows := make([]Candle, 0, weeks*7)
	for w := 0; w < weeks; w++ {
		o, h, l, c := weekFn(w)
		for d := 0; d < 7; d++ {
			rows = append(rows, Candle{
				Date:   start.AddDate(0, 0, w*7+d).Format("2006-01-02"),
				Pair:   "BTCIDR",
				Open:   o,
				High:   h,
				Low:    l,
				Close:  c,
				Volume: 1,
			})
		}
	}
	return rows
}

// swingPattern — minggu 2/7/12 adalah peak, minggu 4/9/14 adalah trough.
func swingPattern(week int) (open, high, low, close float64) {
	switch week {
	case 2, 7, 12:
		return 115, 120, 110, 115
	case 4, 9, 14:
		return 85, 90, 80, 85
	default:
		return 100, 105, 95, 100
	}
}
