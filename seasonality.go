package chronoscalc

import (
	"fmt"
	"slices"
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

	// norm sudah terurut naik, jadi bulan-bulan muncul berurutan: cukup satu
	// pass streaming untuk mengumpulkan close akhir tiap bulan, tanpa map.
	type monthSegment struct {
		key      string // "YYYY-MM"
		month    int    // 1-12
		lastDate string
		close    float64
	}
	segments := make([]monthSegment, 0, len(norm)/28+1)
	for _, c := range norm {
		key := c.Date[:7]
		if len(segments) == 0 || segments[len(segments)-1].key != key {
			_, month, _, _ := dateParts(c.Date)
			segments = append(segments, monthSegment{key: key, month: month})
		}
		seg := &segments[len(segments)-1]
		seg.close = c.Close
		seg.lastDate = c.Date
	}

	if !isMonthEnd(segments[0].lastDate) {
		segments = segments[1:]
	}
	if len(segments) > 0 && !isMonthEnd(segments[len(segments)-1].lastDate) {
		segments = segments[:len(segments)-1]
	}
	if len(segments) < 2 {
		return SeasonalityResult{}, fmt.Errorf("%w: butuh minimal 2 bulan penuh", ErrNotEnoughData)
	}

	type monthlyReturn struct {
		month int
		ret   float64
	}
	returns := make([]monthlyReturn, 0, len(segments)-1)
	for i := 1; i < len(segments); i++ {
		// Bulan hilang: return dari dua bulan lalu tidak boleh dicatat sebagai
		// return bulan ini, karena bukan return satu bulan.
		if !isConsecutiveMonth(segments[i-1].key, segments[i].key) {
			continue
		}
		prev := segments[i-1].close
		cur := segments[i].close
		returns = append(returns, monthlyReturn{
			month: segments[i].month,
			ret:   (cur - prev) / prev,
		})
	}
	if len(returns) == 0 {
		return SeasonalityResult{}, fmt.Errorf("%w: tidak ada bulan berurutan untuk dihitung return-nya", ErrNotEnoughData)
	}

	var byMonth [12][]float64
	for _, r := range returns {
		byMonth[r.month-1] = append(byMonth[r.month-1], r.ret)
	}

	matrix := make([]SeasonalityRow, 0, 12)
	for m := 1; m <= 12; m++ {
		arr := byMonth[m-1]
		row := SeasonalityRow{Month: m, Name: monthNames[m-1]}
		if len(arr) > 0 {
			slices.Sort(arr)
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
		FromMonth:   segments[0].key,
		ToMonth:     segments[len(segments)-1].key,
	}, nil
}

func mean(values []float64) float64 {
	var sum float64
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

// median mengasumsikan values sudah terurut naik.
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
// Kedua key berformat "YYYY-MM".
func isConsecutiveMonth(prev, next string) bool {
	return len(prev) == 7 && len(next) == 7 && monthIndex(next) == monthIndex(prev)+1
}

func monthIndex(key string) int {
	y, _ := digits(key, 0, 4)
	m, _ := digits(key, 5, 7)
	return y*12 + m
}

// isMonthEnd bernilai true kalau date adalah hari terakhir pada bulannya.
func isMonthEnd(date string) bool {
	y, m, d, ok := dateParts(date)
	return ok && d == daysInMonth(y, m)
}
