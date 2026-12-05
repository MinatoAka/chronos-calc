package chronoscalc

import (
	"fmt"
	"sort"
	"time"
)

var monthNames = [...]string{
	"Jan", "Feb", "Mar", "Apr", "May", "Jun",
	"Jul", "Aug", "Sep", "Oct", "Nov", "Dec",
}

// Seasonality menghitung statistik return bulanan per bulan kalender.
//
// Bulan pertama/terakhir yang datanya belum sampai akhir bulan dibuang, karena
// close terakhirnya bukan close akhir bulan. Return bulanan hanya dihitung
// untuk dua bulan yang berurutan; kalau ada bulan yang hilang, return yang
// melompati bulan tersebut dilewati supaya tidak diatribusikan ke bulan
// berikutnya.
func Seasonality(rows []Candle) (SeasonalityResult, error) {
	norm, err := normalize(rows)
	if err != nil {
		return SeasonalityResult{}, err
	}
	if len(norm) < MinCandlesSeasonality {
		return SeasonalityResult{}, fmt.Errorf("%w: butuh minimal %d baris, tersedia %d", ErrNotEnoughData, MinCandlesSeasonality, len(norm))
	}

	closeByMonth := make(map[string]float64)
	monthByKey := make(map[string]time.Month)
	lastByMonth := make(map[string]string)
	for _, c := range norm {
		t, err := time.Parse(DateLayout, c.Date)
		if err != nil {
			return SeasonalityResult{}, fmt.Errorf("%w: %v", ErrInvalidCandle, err)
		}
		key := t.Format("2006-01")
		closeByMonth[key] = c.Close
		monthByKey[key] = t.Month()
		lastByMonth[key] = c.Date
	}

	keys := make([]string, 0, len(closeByMonth))
	for key := range closeByMonth {
		keys = append(keys, key)
	}
	sort.Strings(keys) // format "2006-01" terurut sama dengan kronologis

	if !isMonthEnd(lastByMonth[keys[0]]) {
		keys = keys[1:]
	}
	if len(keys) > 0 && !isMonthEnd(lastByMonth[keys[len(keys)-1]]) {
		keys = keys[:len(keys)-1]
	}
	if len(keys) < 2 {
		return SeasonalityResult{}, fmt.Errorf("%w: butuh minimal 2 bulan penuh", ErrNotEnoughData)
	}

	type monthlyReturn struct {
		month time.Month
		ret   float64
	}
	returns := make([]monthlyReturn, 0, len(keys)-1)
	for i := 1; i < len(keys); i++ {
		// Bulan hilang: return dari dua bulan lalu tidak boleh dicatat sebagai
		// return bulan ini, karena bukan return satu bulan.
		if !isConsecutiveMonth(keys[i-1], keys[i]) {
			continue
		}
		prev := closeByMonth[keys[i-1]]
		cur := closeByMonth[keys[i]]
		returns = append(returns, monthlyReturn{
			month: monthByKey[keys[i]],
			ret:   (cur - prev) / prev,
		})
	}
	if len(returns) == 0 {
		return SeasonalityResult{}, fmt.Errorf("%w: tidak ada bulan berurutan untuk dihitung return-nya", ErrNotEnoughData)
	}

	byMonth := make(map[time.Month][]float64, 12)
	for _, r := range returns {
		byMonth[r.month] = append(byMonth[r.month], r.ret)
	}

	matrix := make([]SeasonalityRow, 0, 12)
	for m := time.January; m <= time.December; m++ {
		arr := byMonth[m]
		row := SeasonalityRow{Month: int(m), Name: monthNames[int(m)-1]}
		if len(arr) > 0 {
			sort.Float64s(arr)
			row.Mean = ptr(mean(arr))
			row.Median = ptr(median(arr))
			row.Winrate = ptr(winrate(arr))
			row.N = len(arr)
		}
		matrix = append(matrix, row)
	}

	return SeasonalityResult{
		Matrix:      matrix,
		MonthsTotal: len(returns),
		FromMonth:   keys[0],
		ToMonth:     keys[len(keys)-1],
	}, nil
}

func mean(values []float64) float64 {
	var sum float64
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

func median(values []float64) float64 {
	n := len(values)
	if n%2 == 1 {
		return values[(n-1)/2]
	}
	return (values[n/2-1] + values[n/2]) / 2
}

func winrate(values []float64) float64 {
	win := 0
	for _, v := range values {
		if v > 0 {
			win++
		}
	}
	return float64(win) / float64(len(values))
}

// isConsecutiveMonth bernilai true kalau next adalah bulan kalender tepat
// setelah prev. Dipakai untuk melewati return yang melompati bulan hilang.
func isConsecutiveMonth(prev, next string) bool {
	t, err := time.Parse("2006-01", prev)
	if err != nil {
		return false
	}
	return t.AddDate(0, 1, 0).Format("2006-01") == next
}

// isMonthEnd bernilai true kalau date adalah hari terakhir pada bulannya.
func isMonthEnd(date string) bool {
	t, err := time.Parse(DateLayout, date)
	if err != nil {
		return false
	}
	return t.AddDate(0, 0, 1).Month() != t.Month()
}
