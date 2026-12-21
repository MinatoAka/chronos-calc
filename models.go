package chronoscalc

import "errors"

// Sentinel error yang bisa dicek dengan errors.Is.
var (
	ErrNoData        = errors.New("chronos-calc: data kosong")
	ErrNotEnoughData = errors.New("chronos-calc: data tidak cukup")
	ErrInvalidPeriod = errors.New("chronos-calc: period tidak valid")
	ErrInvalidCandle = errors.New("chronos-calc: candle tidak valid")
	ErrInvalidOption = errors.New("chronos-calc: opsi tidak valid")
)

// Jumlah candle minimum untuk fungsi dengan periode bawaan.
const (
	// MinCandlesEMATrend adalah minimum untuk EMATrend (EMA20 vs EMA50).
	MinCandlesEMATrend = 50
	// MinCandlesEMACross adalah minimum untuk EMACross dengan periode 20.
	MinCandlesEMACross = 21
	// MinCandlesSeasonality adalah minimum baris harian untuk Seasonality.
	MinCandlesSeasonality = 365
)

// Trend adalah arah tren hasil perbandingan dua moving average.
type Trend string

const (
	TrendBullish Trend = "BULLISH"
	TrendBearish Trend = "BEARISH"
	TrendNeutral Trend = "NEUTRAL"
)

// CrossType adalah hasil deteksi perpotongan harga dengan moving average.
type CrossType string

const (
	CrossNone    CrossType = "NONE"
	CrossBullish CrossType = "BULLISH_CROSS"
	CrossBearish CrossType = "BEARISH_CROSS"
)

// SMATrendResult adalah hasil analisis SMA 20/50/200.
type SMATrendResult struct {
	Pair      string   `json:"pair"`
	AsOf      string   `json:"as_of"`
	Close     float64  `json:"close"`
	SMA20     *float64 `json:"sma20"`
	SMA50     *float64 `json:"sma50"`
	SMA200    *float64 `json:"sma200"`
	RowsCount int      `json:"rows_count"`
}

// EMATrendResult adalah hasil perbandingan dua EMA.
//
// ShortPeriod/LongPeriod diisi supaya hasil tetap jelas walaupun periode
// dikustomisasi lewat EMATrendWith.
type EMATrendResult struct {
	Pair        string   `json:"pair"`
	AsOf        string   `json:"as_of"`
	Close       float64  `json:"close"`
	ShortPeriod int      `json:"short_period"`
	LongPeriod  int      `json:"long_period"`
	ShortEMA    *float64 `json:"short_ema"`
	LongEMA     *float64 `json:"long_ema"`
	Trend       Trend    `json:"trend"`
	RowsCount   int      `json:"rows_count"`
}

// EMACrossResult adalah hasil deteksi harga (Close) yang menembus EMA.
type EMACrossResult struct {
	Pair      string    `json:"pair"`
	AsOf      string    `json:"as_of"`
	Close     float64   `json:"close"`
	PrevClose float64   `json:"prev_close"`
	Period    int       `json:"period"`
	EMA       *float64  `json:"ema"`
	PrevEMA   *float64  `json:"prev_ema"`
	CrossType CrossType `json:"cross_type"`
	RowsCount int       `json:"rows_count"`
}

// MACDResult adalah nilai terakhir garis MACD, garis signal, dan
// histogramnya (MACD - Signal).
type MACDResult struct {
	MACD      float64 `json:"macd"`
	Signal    float64 `json:"signal"`
	Histogram float64 `json:"histogram"`
}

// BollingerResult adalah band atas, tengah (SMA), dan bawah Bollinger
// terakhir.
type BollingerResult struct {
	Upper  float64 `json:"upper"`
	Middle float64 `json:"middle"`
	Lower  float64 `json:"lower"`
}

// SeasonalityRow adalah statistik return untuk satu bulan kalender.
type SeasonalityRow struct {
	Month   int      `json:"month"`
	Name    string   `json:"name"`
	Mean    *float64 `json:"mean"`
	Median  *float64 `json:"median"`
	Winrate *float64 `json:"winrate"`
	N       int      `json:"n"`
}

// SeasonalityResult adalah hasil analisis musiman bulanan.
type SeasonalityResult struct {
	Matrix      []SeasonalityRow `json:"matrix"`
	MonthsTotal int              `json:"months_total"`
	FromMonth   string           `json:"from_month"` // YYYY-MM
	ToMonth     string           `json:"to_month"`   // YYYY-MM
}

// SRLevel adalah satu level support atau resistance.
type SRLevel struct {
	Price float64 `json:"price"`
	Count int     `json:"count"`
}

// SRResult adalah hasil analisis support & resistance mingguan.
type SRResult struct {
	CurrentPrice float64   `json:"current_price"`
	Resistances  []SRLevel `json:"resistances"`
	Supports     []SRLevel `json:"supports"`
	WeeksCount   int       `json:"weeks_count"`
}

// SROptions mengatur perilaku SupportResistance.
//
// TolerancePct wajib diisi (> 0 dan finite) dan menjadi fallback untuk
// ClusterTolerancePct dan MinDistancePct kalau keduanya nol.
//
// ClusterTolerancePct adalah lebar maksimum (relatif terhadap harga terendah
// di cluster) untuk menggabungkan swing high/low yang berdekatan menjadi satu
// level. MinDistancePct adalah jarak minimum level dari harga terakhir supaya
// dianggap support/resistance. Memisahkan keduanya membuat perubahan lebar
// cluster tidak ikut mengubah level yang terlalu dekat dengan harga.
//
// Field lain boleh nol dan akan memakai nilai bawaan: Window 2, MaxLevels 2,
// MinWeeks 10.
type SROptions struct {
	TolerancePct        float64
	ClusterTolerancePct float64
	MinDistancePct      float64
	Window              int
	MaxLevels           int
	MinWeeks            int
}

const (
	defaultSRWindow    = 2
	defaultSRMaxLevels = 2
	defaultSRMinWeeks  = 10
)

func (o SROptions) withDefaults() SROptions {
	if o.ClusterTolerancePct == 0 {
		o.ClusterTolerancePct = o.TolerancePct
	}
	if o.MinDistancePct == 0 {
		o.MinDistancePct = o.TolerancePct
	}
	if o.Window == 0 {
		o.Window = defaultSRWindow
	}
	if o.MaxLevels == 0 {
		o.MaxLevels = defaultSRMaxLevels
	}
	if o.MinWeeks == 0 {
		o.MinWeeks = defaultSRMinWeeks
	}
	return o
}
