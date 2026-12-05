package chronoscalc

import (
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestAggregateWeekly(t *testing.T) {
	rows := []Candle{
		{Date: "2024-01-01", Open: 100, High: 110, Low: 95, Close: 105, Volume: 10},
		{Date: "2024-01-02", Open: 105, High: 120, Low: 100, Close: 115, Volume: 20},
		{Date: "2024-01-08", Open: 115, High: 125, Low: 110, Close: 120, Volume: 15},
	}
	weekly, err := AggregateWeekly(rows)
	if err != nil {
		t.Fatalf("AggregateWeekly: %v", err)
	}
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

func TestAggregateWeeklyOpenCloseAndDate(t *testing.T) {
	rows := []Candle{
		{Date: "2024-01-01", Pair: "BTCIDR", Open: 100, High: 110, Low: 95, Close: 105, Volume: 10},
		{Date: "2024-01-02", Pair: "BTCIDR", Open: 105, High: 120, Low: 100, Close: 115, Volume: 20},
		{Date: "2024-01-08", Pair: "BTCIDR", Open: 115, High: 125, Low: 110, Close: 120, Volume: 15},
	}

	weekly, err := AggregateWeekly(rows)
	if err != nil {
		t.Fatalf("AggregateWeekly: %v", err)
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

func TestAggregateWeeklySortsInput(t *testing.T) {
	rows := []Candle{
		{Date: "2024-01-08", Open: 115, High: 125, Low: 110, Close: 120, Volume: 15},
		{Date: "2024-01-02", Open: 105, High: 120, Low: 100, Close: 115, Volume: 20},
		{Date: "2024-01-01", Open: 100, High: 110, Low: 95, Close: 105, Volume: 10},
	}
	weekly, err := AggregateWeekly(rows)
	if err != nil {
		t.Fatalf("AggregateWeekly: %v", err)
	}
	if len(weekly) != 2 {
		t.Fatalf("harusnya 2 minggu, dapat %d", len(weekly))
	}
	if weekly[0].High != 120 || weekly[1].High != 125 {
		t.Errorf("urutan minggu salah: %+v", weekly)
	}
}

func TestAggregateWeeklyUsesMonday(t *testing.T) {
	rows := []Candle{
		{Date: "2024-01-03", Open: 100, High: 100, Low: 100, Close: 100},
		{Date: "2024-01-04", Open: 100, High: 100, Low: 100, Close: 100},
	}
	weekly, err := AggregateWeekly(rows)
	if err != nil {
		t.Fatalf("AggregateWeekly: %v", err)
	}
	if weekly[0].Date != "2024-01-01" {
		t.Errorf("Date = %s, mau Senin 2024-01-01", weekly[0].Date)
	}
}

func TestSupportResistanceNotEnoughData(t *testing.T) {
	rows := []Candle{{Date: "2024-01-01", Open: 100, High: 100, Low: 100, Close: 100}}
	if _, err := SupportResistance(rows, SROptions{TolerancePct: 0.005}); !errors.Is(err, ErrNotEnoughData) {
		t.Errorf("err = %v, mau ErrNotEnoughData", err)
	}
}

func TestSupportResistanceInvalidTolerance(t *testing.T) {
	rows := makeWeeklyCandles(20, swingPattern)
	for _, tolerance := range []float64{0, -0.01, math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, err := SupportResistance(rows, SROptions{TolerancePct: tolerance}); !errors.Is(err, ErrInvalidOption) {
			t.Errorf("tolerance %v: err = %v, mau ErrInvalidOption", tolerance, err)
		}
	}
}

func TestSupportResistanceInvalidOptions(t *testing.T) {
	rows := makeWeeklyCandles(20, swingPattern)
	for _, opts := range []SROptions{
		{TolerancePct: 0.01, Window: -1},
		{TolerancePct: 0.01, MaxLevels: -1},
		{TolerancePct: 0.01, MinWeeks: -1},
	} {
		if _, err := SupportResistance(rows, opts); !errors.Is(err, ErrInvalidOption) {
			t.Errorf("opts %+v: err = %v, mau ErrInvalidOption", opts, err)
		}
	}
}

func TestSupportResistanceNotEnoughWeeks(t *testing.T) {
	rows := makeWeeklyCandles(9, swingPattern)
	if _, err := SupportResistance(rows, SROptions{TolerancePct: 0.01}); !errors.Is(err, ErrNotEnoughData) {
		t.Errorf("err = %v, mau ErrNotEnoughData", err)
	}
}

func TestSupportResistanceLevels(t *testing.T) {
	rows := makeWeeklyCandles(20, swingPattern)

	res, err := SupportResistance(rows, SROptions{TolerancePct: 0.01})
	if err != nil {
		t.Fatalf("SupportResistance: %v", err)
	}
	if res.CurrentPrice != 100 {
		t.Errorf("CurrentPrice = %v, mau 100", res.CurrentPrice)
	}
	if res.WeeksCount != 20 {
		t.Errorf("WeeksCount = %d, mau 20", res.WeeksCount)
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

func TestSupportResistanceOptions(t *testing.T) {
	rows := makeWeeklyCandles(20, multiLevelPattern)

	res, err := SupportResistance(rows, SROptions{TolerancePct: 0.01, MaxLevels: 1})
	if err != nil {
		t.Fatalf("SupportResistance: %v", err)
	}
	if len(res.Resistances) != 1 || res.Resistances[0].Price != 120 {
		t.Errorf("Resistances = %+v, mau 1 level 120", res.Resistances)
	}
	if len(res.Supports) != 1 || res.Supports[0].Price != 80 {
		t.Errorf("Supports = %+v, mau 1 level 80", res.Supports)
	}

	// Window lebih kecil dan MinWeeks lebih longgar harus tetap jalan.
	if _, err := SupportResistance(rows, SROptions{TolerancePct: 0.01, Window: 1, MinWeeks: 5}); err != nil {
		t.Errorf("opsi custom: %v", err)
	}
}

// TestSupportResistanceClusterTolerance memastikan lebar cluster hanya
// mengatur penggabungan swing, bukan jarak level dari harga.
func TestSupportResistanceClusterTolerance(t *testing.T) {
	rows := makeWeeklyCandles(20, splitLevelPattern)

	// Default: cluster 1% -> 120 dan 122 belum tergabung (selisih 1,67%).
	base, err := SupportResistance(rows, SROptions{TolerancePct: 0.01, MaxLevels: 10})
	if err != nil {
		t.Fatalf("SupportResistance: %v", err)
	}
	wantR := []SRLevel{{Price: 105, Count: 1}, {Price: 120, Count: 1}, {Price: 122, Count: 1}}
	if !reflect.DeepEqual(base.Resistances, wantR) {
		t.Errorf("Resistances = %+v, mau %+v", base.Resistances, wantR)
	}
	wantS := []SRLevel{{Price: 81, Count: 1}, {Price: 80, Count: 1}}
	if !reflect.DeepEqual(base.Supports, wantS) {
		t.Errorf("Supports = %+v, mau %+v", base.Supports, wantS)
	}

	// Cluster 2%: 120+122 -> 121 (2x), 80+81 -> 80,5 (2x).
	merged, err := SupportResistance(rows, SROptions{
		TolerancePct:        0.01,
		ClusterTolerancePct: 0.02,
		MaxLevels:           10,
	})
	if err != nil {
		t.Fatalf("SupportResistance: %v", err)
	}
	wantR = []SRLevel{{Price: 105, Count: 1}, {Price: 121, Count: 2}}
	if !reflect.DeepEqual(merged.Resistances, wantR) {
		t.Errorf("Resistances = %+v, mau %+v", merged.Resistances, wantR)
	}
	wantS = []SRLevel{{Price: 80.5, Count: 2}}
	if !reflect.DeepEqual(merged.Supports, wantS) {
		t.Errorf("Supports = %+v, mau %+v", merged.Supports, wantS)
	}
}

// TestSupportResistanceMinDistanceIndependent memastikan MinDistancePct bisa
// dipakai tanpa mengubah ClusterTolerancePct.
func TestSupportResistanceMinDistanceIndependent(t *testing.T) {
	rows := makeWeeklyCandles(20, splitLevelPattern)

	res, err := SupportResistance(rows, SROptions{
		TolerancePct:        0.01,
		ClusterTolerancePct: 0.02,
		MinDistancePct:      0.10, // level <= 110 tidak dianggap resistance
		MaxLevels:           10,
	})
	if err != nil {
		t.Fatalf("SupportResistance: %v", err)
	}
	// 105 tersaring, tapi penggabungan 120+122 tetap 121 (2x).
	wantR := []SRLevel{{Price: 121, Count: 2}}
	if !reflect.DeepEqual(res.Resistances, wantR) {
		t.Errorf("Resistances = %+v, mau %+v", res.Resistances, wantR)
	}
	wantS := []SRLevel{{Price: 80.5, Count: 2}}
	if !reflect.DeepEqual(res.Supports, wantS) {
		t.Errorf("Supports = %+v, mau %+v", res.Supports, wantS)
	}
}

// TestSupportResistanceSplitDefaults memastikan field baru yang nol tetap
// memakai TolerancePct, jadi output v2.0.1 tidak berubah.
func TestSupportResistanceSplitDefaults(t *testing.T) {
	rows := makeWeeklyCandles(20, splitLevelPattern)

	legacy, err := SupportResistance(rows, SROptions{TolerancePct: 0.01, MaxLevels: 10})
	if err != nil {
		t.Fatalf("SupportResistance: %v", err)
	}
	explicit, err := SupportResistance(rows, SROptions{
		TolerancePct:        0.01,
		ClusterTolerancePct: 0.01,
		MinDistancePct:      0.01,
		MaxLevels:           10,
	})
	if err != nil {
		t.Fatalf("SupportResistance: %v", err)
	}
	if !reflect.DeepEqual(legacy, explicit) {
		t.Errorf("output beda:\nlegacy  =%+v\nexplicit=%+v", legacy, explicit)
	}
}

func TestSupportResistanceInvalidSplitOptions(t *testing.T) {
	rows := makeWeeklyCandles(20, swingPattern)
	for _, opts := range []SROptions{
		{TolerancePct: 0.01, ClusterTolerancePct: -0.01},
		{TolerancePct: 0.01, ClusterTolerancePct: math.NaN()},
		{TolerancePct: 0.01, ClusterTolerancePct: math.Inf(1)},
		{TolerancePct: 0.01, MinDistancePct: -0.01},
		{TolerancePct: 0.01, MinDistancePct: math.NaN()},
		{TolerancePct: 0.01, MinDistancePct: math.Inf(-1)},
	} {
		if _, err := SupportResistance(rows, opts); !errors.Is(err, ErrInvalidOption) {
			t.Errorf("opts %+v: err = %v, mau ErrInvalidOption", opts, err)
		}
	}
}

func TestSupportResistanceEmptyLevelsJSON(t *testing.T) {
	rows := makeWeeklyCandles(20, func(int) (float64, float64, float64, float64) {
		return 100, 100, 100, 100
	})

	res, err := SupportResistance(rows, SROptions{TolerancePct: 0.01})
	if err != nil {
		t.Fatalf("SupportResistance: %v", err)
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

func TestSupportResistanceDoesNotMutateInput(t *testing.T) {
	rows := makeWeeklyCandles(20, swingPattern)
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	before := append([]Candle(nil), rows...)

	if _, err := SupportResistance(rows, SROptions{TolerancePct: 0.01}); err != nil {
		t.Fatalf("SupportResistance: %v", err)
	}
	for i := range rows {
		if rows[i] != before[i] {
			t.Fatalf("input berubah di index %d", i)
		}
	}
}

// makeWeeklyCandles membuat data harian dari pola per minggu.
func makeWeeklyCandles(weeks int, weekFn func(week int) (open, high, low, close float64)) []Candle {
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC) // Senin
	rows := make([]Candle, 0, weeks*7)
	for w := 0; w < weeks; w++ {
		o, h, l, c := weekFn(w)
		for d := 0; d < 7; d++ {
			rows = append(rows, Candle{
				Date:   start.AddDate(0, 0, w*7+d).Format(DateLayout),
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

// swingPattern: minggu 2/7/12 adalah peak, minggu 4/9/14 adalah trough.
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

// splitLevelPattern punya dua resistance berdekatan (120 & 122), satu
// resistance dekat harga (105), dan dua support berdekatan (80 & 81).
func splitLevelPattern(week int) (open, high, low, close float64) {
	switch week {
	case 2:
		return 110, 120, 110, 110
	case 7:
		return 110, 122, 110, 110
	case 12:
		return 100, 105, 100, 100
	case 4:
		return 90, 100, 80, 90
	case 9:
		return 90, 100, 81, 90
	default:
		return 100, 100, 100, 100
	}
}

// multiLevelPattern menghasilkan dua level resistance dan dua level support.
func multiLevelPattern(week int) (open, high, low, close float64) {
	switch week {
	case 2, 12:
		return 115, 120, 110, 115
	case 7, 17:
		return 135, 140, 130, 135
	case 4, 14:
		return 85, 90, 80, 85
	case 9:
		return 65, 70, 60, 65
	default:
		return 100, 105, 95, 100
	}
}
