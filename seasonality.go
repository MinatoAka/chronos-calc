package chronoscalc

import (
	"sort"
	"time"
)

// ComputeSeasonality — hitung return bulanan per bulan (Mean, Median, Winrate, N).
// Bulan pertama/terakhir yang datanya belum sampai akhir bulan tidak dihitung.
func ComputeSeasonality(rows []Candle) SeasonalityResult {
	if len(rows) < 365 {
		return SeasonalityResult{Error: "Data tidak cukup (min 365 baris)"}
	}

	// Clone & sort untuk konsistensi dan mencegah side-effect
	sortedRows := make([]Candle, len(rows))
	copy(sortedRows, rows)
	sort.Slice(sortedRows, func(i, j int) bool {
		return sortedRows[i].Date < sortedRows[j].Date
	})

	// Ambil close terakhir per bulan (YYYY-MM) menggunakan time.Parse agar aman.
	// monthLastDate dipakai untuk memastikan bulan tersebut sudah lengkap.
	monthClose := make(map[string]float64)
	monthLastDate := make(map[string]time.Time)
	for _, r := range sortedRows {
		t, err := time.Parse("2006-01-02", r.Date)
		if err != nil {
			continue // Skip baris dengan format tanggal tidak valid
		}
		ym := t.Format("2006-01")
		monthClose[ym] = r.Close
		monthLastDate[ym] = t
	}

	if len(monthClose) == 0 {
		return SeasonalityResult{Error: "Data tanggal valid tidak cukup"}
	}

	var sortedYM []string
	for ym := range monthClose {
		sortedYM = append(sortedYM, ym)
	}
	sort.Strings(sortedYM)

	// Return bulanan hanya akurat kalau close yang dipakai adalah close akhir bulan.
	// Jadi buang bulan pertama/terakhir yang datanya belum sampai akhir bulan.
	if !isMonthEnd(monthLastDate[sortedYM[0]]) {
		sortedYM = sortedYM[1:]
	}
	if len(sortedYM) > 0 && !isMonthEnd(monthLastDate[sortedYM[len(sortedYM)-1]]) {
		sortedYM = sortedYM[:len(sortedYM)-1]
	}
	if len(sortedYM) < 2 {
		return SeasonalityResult{Error: "Data bulanan tidak cukup"}
	}

	// Hitung return bulanan
	var monthlyReturns []struct {
		ym  string
		ret float64
	}
	for i := 1; i < len(sortedYM); i++ {
		prev, cur := monthClose[sortedYM[i-1]], monthClose[sortedYM[i]]
		if prev > 0 {
			monthlyReturns = append(monthlyReturns, struct {
				ym  string
				ret float64
			}{sortedYM[i], (cur - prev) / prev})
		}
	}

	// Kelompokkan return per bulan (1-12)
	byMonth := make(map[int][]float64)
	for _, m := range monthlyReturns {
		t, err := time.Parse("2006-01", m.ym)
		if err != nil {
			continue
		}
		mIdx := int(t.Month())
		byMonth[mIdx] = append(byMonth[mIdx], m.ret)
	}

	monthNames := []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Okt", "Nov", "Des"}
	var matrix []SeasonalityRow

	for m := 1; m <= 12; m++ {
		arr := byMonth[m]
		if len(arr) == 0 {
			matrix = append(matrix, SeasonalityRow{Bulan: monthNames[m-1], N: 0})
			continue
		}

		sort.Float64s(arr)
		var sum float64
		for _, v := range arr {
			sum += v
		}
		mean := sum / float64(len(arr))

		var median float64
		if len(arr)%2 == 1 {
			median = arr[(len(arr)-1)/2]
		} else {
			median = (arr[len(arr)/2-1] + arr[len(arr)/2]) / 2
		}

		win := 0
		for _, v := range arr {
			if v > 0 {
				win++
			}
		}
		winrate := float64(win) / float64(len(arr))

		matrix = append(matrix, SeasonalityRow{
			Bulan: monthNames[m-1], Mean: &mean, Median: &median, Winrate: &winrate, N: len(arr),
		})
	}

	yearsSpan := ""
	if len(sortedYM) > 0 {
		yearsSpan = sortedYM[0] + " s/d " + sortedYM[len(sortedYM)-1]
	}

	return SeasonalityResult{
		Matrix:      matrix,
		MonthsTotal: len(monthlyReturns),
		YearsSpan:   yearsSpan,
	}
}

// isMonthEnd — true kalau t adalah hari terakhir pada bulannya.
func isMonthEnd(t time.Time) bool {
	return t.AddDate(0, 0, 1).Month() != t.Month()
}
