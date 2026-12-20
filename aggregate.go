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
	return aggregateWeekly(norm), nil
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
	return aggregateBy(norm, aggMonthly, len(norm)/28+1), nil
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
	return aggregateBy(norm, aggYearly, len(norm)/365+1), nil
}

type aggKind int

const (
	aggWeekly aggKind = iota
	aggMonthly
	aggYearly
)

func aggregateWeekly(rows []Candle) []Candle {
	return aggregateBy(rows, aggWeekly, len(rows)/7+1)
}

// aggregateBy mengelompokkan candle yang sudah dinormalize (terurut naik)
// per periode yang ditentukan kind: Open dari candle pertama, High
// tertinggi, Low terendah, Close dari candle terakhir, dan Volume
// dijumlahkan. capacity hanya petunjuk kapasitas slice hasil.
//
// Deteksi periode baru tidak mem-parse tanggal per candle: bulanan/tahunan
// memakai slice string "YYYY-MM"/"YYYY" dari tanggal yang sudah tervalidasi,
// sedangkan mingguan membandingkan tanggal dengan hari Minggu periode
// berjalan yang hanya dihitung ulang saat minggunya berganti.
func aggregateBy(rows []Candle, kind aggKind, capacity int) []Candle {
	out := make([]Candle, 0, capacity)
	var curKey string // bulanan: "YYYY-MM", tahunan: "YYYY", mingguan: Minggu periode berjalan
	for _, r := range rows {
		var start string
		isNew := false
		switch kind {
		case aggWeekly:
			if len(out) == 0 || r.Date > curKey {
				start = weekStart(r.Date)
				curKey = weekEnd(start)
				isNew = true
			}
		case aggMonthly:
			if len(out) == 0 || r.Date[:7] != curKey {
				curKey = r.Date[:7]
				start = curKey + "-01"
				isNew = true
			}
		case aggYearly:
			if len(out) == 0 || r.Date[:4] != curKey {
				curKey = r.Date[:4]
				start = curKey + "-01-01"
				isNew = true
			}
		}
		if isNew {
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

// weekEnd mengembalikan tanggal Minggu dari tanggal Senin yang diberikan.
func weekEnd(monday string) string {
	t, err := time.Parse(DateLayout, monday)
	if err != nil {
		return monday
	}
	return t.AddDate(0, 0, 6).Format(DateLayout)
}
