package chronoscalc

import "time"

// AggregateWeekly menggabungkan candle harian menjadi candle mingguan.
// Input disortir dan divalidasi dulu, jadi tidak perlu sudah terurut.
// Tanggal candle mingguan adalah hari Senin pada minggu tersebut.
func AggregateWeekly(rows []Candle) ([]Candle, error) {
	norm, err := normalize(rows)
	if err != nil {
		return nil, err
	}
	return aggregateBy(norm, weekStart, len(norm)/7+1), nil
}

// AggregateMonthly menggabungkan candle harian menjadi candle bulanan.
// Input disortir dan divalidasi dulu, jadi tidak perlu sudah terurut.
// Tanggal candle bulanan adalah hari pertama pada bulan tersebut.
// Periode terakhir yang belum selesai tetap disertakan, sama seperti
// AggregateWeekly, supaya caller dapat memakai bulan berjalan.
func AggregateMonthly(rows []Candle) ([]Candle, error) {
	norm, err := normalize(rows)
	if err != nil {
		return nil, err
	}
	return aggregateBy(norm, monthStart, len(norm)/28+1), nil
}

// AggregateYearly menggabungkan candle harian menjadi candle tahunan.
// Input disortir dan divalidasi dulu, jadi tidak perlu sudah terurut.
// Tanggal candle tahunan adalah 1 Januari pada tahun tersebut.
// Periode terakhir yang belum selesai tetap disertakan, sama seperti
// AggregateWeekly, supaya caller dapat memakai tahun berjalan.
func AggregateYearly(rows []Candle) ([]Candle, error) {
	norm, err := normalize(rows)
	if err != nil {
		return nil, err
	}
	return aggregateBy(norm, yearStart, len(norm)/365+1), nil
}

func aggregateWeekly(rows []Candle) []Candle {
	return aggregateBy(rows, weekStart, len(rows)/7+1)
}

// aggregateBy mengelompokkan candle yang sudah dinormalize (terurut naik)
// per periode yang ditentukan startOf: Open dari candle pertama, High
// tertinggi, Low terendah, Close dari candle terakhir, dan Volume
// dijumlahkan. capacity hanya petunjuk kapasitas slice hasil.
func aggregateBy(rows []Candle, startOf func(date string) string, capacity int) []Candle {
	out := make([]Candle, 0, capacity)
	for _, r := range rows {
		start := startOf(r.Date)
		if len(out) == 0 || out[len(out)-1].Date != start {
			c := r
			c.Date = start
			out = append(out, c)
			continue
		}

		cur := &out[len(out)-1]
		if r.High > cur.High {
			cur.High = r.High
		}
		if r.Low < cur.Low {
			cur.Low = r.Low
		}
		cur.Close = r.Close
		cur.Volume += r.Volume
	}
	return out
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

// monthStart mengembalikan tanggal hari pertama pada bulan tanggal date (UTC).
func monthStart(date string) string {
	t, err := time.Parse(DateLayout, date)
	if err != nil {
		return date
	}
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC).Format(DateLayout)
}

// yearStart mengembalikan tanggal 1 Januari pada tahun tanggal date (UTC).
func yearStart(date string) string {
	t, err := time.Parse(DateLayout, date)
	if err != nil {
		return date
	}
	return time.Date(t.Year(), time.January, 1, 0, 0, 0, 0, time.UTC).Format(DateLayout)
}
