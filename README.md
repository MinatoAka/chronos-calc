# chronos-calc

[![Go Version](https://img.shields.io/badge/Go-1.26.0-00ADD8?logo=go)](https://go.dev/)
[![Go Reference](https://pkg.go.dev/badge/github.com/MinatoAka/chronos-calc/v2.svg)](https://pkg.go.dev/github.com/MinatoAka/chronos-calc/v2)
[![Go Tests](https://github.com/MinatoAka/chronos-calc/actions/workflows/go.yml/badge.svg)](https://github.com/MinatoAka/chronos-calc/actions/workflows/go.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

Library perhitungan indikator teknikal untuk data OHLCV: SMA, EMA, seasonality
bulanan, agregasi candle harian menjadi mingguan/bulanan/tahunan, dan
support/resistance mingguan. Tanpa dependensi selain standard library Go.

## Fitur

- **SMA** — rata-rata sederhana dengan periode bebas, plus profil SMA 20/50/200.
- **EMA** — exponential moving average dengan seed SMA, plus perbandingan dua
  periode dan deteksi cross terhadap harga.
- **RSI, MACD, Bollinger, ATR** — momentum dan volatilitas gaya skalar seperti
  SMA/EMA: RSI dan ATR memakai smoothing Wilder, MACD bawaan 12/26/9 lengkap
  dengan signal dan histogram, Bollinger memakai deviasi standar populasi.
- **Seasonality** — statistik return bulanan (mean, median, winrate, N).
- **Agregasi candle** — gabungkan candle harian menjadi mingguan, bulanan,
  atau tahunan.
- **Support & Resistance** — swing high/low mingguan dengan clustering yang
  toleransinya bisa diatur.
- **Fungsi murni** — input tidak pernah diubah, aman dipakai bersamaan.
- **Validasi ketat** — tanggal kosong, harga NaN/Inf, volume negatif, dan OHLC
  tidak konsisten ditolak dengan error.
- **Error yang bisa dicek** — memakai sentinel error dan `errors.Is`.

## Instalasi

```bash
go get github.com/MinatoAka/chronos-calc/v2@v2.3.0
```

Membutuhkan Go 1.26 atau lebih baru.

## Mulai cepat

```go
package main

import (
    "fmt"

    "github.com/MinatoAka/chronos-calc/v2"
)

func main() {
    candles := []chronoscalc.Candle{
        {Date: "2024-01-01", Pair: "btcidr", Open: 100, High: 110, Low: 95, Close: 105, Volume: 10},
        {Date: "2024-01-02", Pair: "btcidr", Open: 105, High: 120, Low: 100, Close: 115, Volume: 20},
        // minimal 50 candle untuk EMATrend
    }

    trend, err := chronoscalc.EMATrend(candles)
    if err != nil {
        panic(err)
    }
    fmt.Println(trend.Trend) // BULLISH / BEARISH / NEUTRAL
}
```

## Referensi API

| Fungsi | Signature | Keterangan |
| :--- | :--- | :--- |
| `SMA` | `SMA(values []float64, period int) (float64, error)` | Rata-rata `period` nilai terakhir |
| `EMA` | `EMA(values []float64, period int) (float64, error)` | EMA dengan seed SMA |
| `SMATrend` | `SMATrend(rows []Candle) (SMATrendResult, error)` | SMA 20/50/200 + metadata |
| `EMATrend` | `EMATrend(rows []Candle) (EMATrendResult, error)` | Bandingkan EMA20 vs EMA50 |
| `EMATrendWith` | `EMATrendWith(rows []Candle, short, long int) (EMATrendResult, error)` | Bandingkan dua periode bebas |
| `EMACross` | `EMACross(rows []Candle) (EMACrossResult, error)` | Deteksi Close menembus EMA20 |
| `EMACrossWith` | `EMACrossWith(rows []Candle, period int) (EMACrossResult, error)` | Cross dengan periode bebas |
| `RSI` | `RSI(values []float64, period int) (float64, error)` | RSI smoothing Wilder, nilai terakhir |
| `MACD` | `MACD(values []float64) (MACDResult, error)` | MACD 12/26/9 + signal + histogram |
| `MACDWith` | `MACDWith(values []float64, short, long, signal int) (MACDResult, error)` | MACD dengan periode bebas |
| `Bollinger` | `Bollinger(values []float64) (BollingerResult, error)` | Bollinger Bands 20 dengan deviasi 2.0 |
| `BollingerWith` | `BollingerWith(values []float64, period int, deviations float64) (BollingerResult, error)` | Bollinger dengan periode/deviasi bebas |
| `ATR` | `ATR(rows []Candle, period int) (float64, error)` | Average True Range smoothing Wilder |
| `Seasonality` | `Seasonality(rows []Candle) (SeasonalityResult, error)` | Statistik return bulanan |
| `AggregateWeekly` | `AggregateWeekly(rows []Candle) ([]Candle, error)` | Gabungkan candle harian jadi mingguan (tanggal Senin) |
| `AggregateMonthly` | `AggregateMonthly(rows []Candle) ([]Candle, error)` | Gabungkan candle harian jadi bulanan (tanggal hari pertama) |
| `AggregateYearly` | `AggregateYearly(rows []Candle) ([]Candle, error)` | Gabungkan candle harian jadi tahunan (tanggal 1 Januari) |
| `SupportResistance` | `SupportResistance(rows []Candle, opts SROptions) (SRResult, error)` | Swing high/low mingguan |

RSI dan ATR memakai smoothing Wilder (rata-rata pertama dari SMA, lalu
`(avg*(period-1)+nilai)/period`). RSI harga datar menghasilkan 50. Bollinger
memakai standar deviasi populasi dari window terakhir. Garis signal MACD
di-seed dari SMA signal nilai MACD pertama (mulai index `long-1`), sama
seperti seed EMA pada library ini.

### Tipe hasil

```go
type EMATrendResult struct {
    Pair        string
    AsOf        string // YYYY-MM-DD
    Close       float64
    ShortPeriod int
    LongPeriod  int
    ShortEMA    *float64
    LongEMA     *float64
    Trend       Trend
    RowsCount   int
}
```

`Trend` dan `CrossType` adalah tipe string dengan konstanta:

```go
chronoscalc.TrendBullish // "BULLISH"
chronoscalc.TrendBearish // "BEARISH"
chronoscalc.TrendNeutral // "NEUTRAL"

chronoscalc.CrossBullish // "BULLISH_CROSS"
chronoscalc.CrossBearish // "BEARISH_CROSS"
chronoscalc.CrossNone    // "NONE"
```

### Support & Resistance

```go
res, err := chronoscalc.SupportResistance(candles, chronoscalc.SROptions{
    TolerancePct:        0.005, // wajib; fallback untuk dua field di bawah
    ClusterTolerancePct: 0.02,  // opsional, default = TolerancePct
    MinDistancePct:      0.005, // opsional, default = TolerancePct
    Window:              2,     // opsional, default 2
    MaxLevels:           2,     // opsional, default 2
    MinWeeks:            10,    // opsional, default 10
})
```

`ClusterTolerancePct` mengatur seberapa lebar swing high/low yang boleh
digabung jadi satu level; `MinDistancePct` mengatur jarak minimum level dari
harga terakhir. Keduanya dipisah supaya menaikkan lebar cluster tidak ikut
menghilangkan level yang dekat dengan harga. Kalau tidak diisi, keduanya
memakai `TolerancePct` sehingga perilaku lama tetap sama.

`Resistances` selalu slice kosong (bukan `nil`) kalau tidak ada level, jadi
aman di-marshal ke JSON sebagai `[]`.

## Aturan data

Fungsi analisis menerima `[]Candle` dan memprosesnya dengan aturan berikut:

- Salinan input disortir naik berdasarkan `Date`, lalu tanggal duplikat dibuang
  (baris terakhir menang). Karena formatnya `YYYY-MM-DD`, urutan string sama
  dengan urutan kronologis.
- `Date` wajib berformat `YYYY-MM-DD` (konstanta `DateLayout`).
- `Open`, `High`, `Low`, `Close` harus lebih dari 0 dan berupa angka finite.
- `Volume` harus finite dan tidak negatif; nilai 0 diterima.
- `High >= max(Open, Close)` dan `Low <= min(Open, Close)`.

Input yang melanggar aturan menghasilkan error `ErrInvalidCandle`, bukan angka
palsu.

## Kebutuhan data minimum

| Fungsi | Minimum |
| :--- | :--- |
| `SMATrend` | 2 candle (`SMA50`/`SMA200` bernilai `nil` kalau data belum cukup) |
| `EMATrend` | 50 candle |
| `EMACross` | 21 candle |
| `RSI` | `period+1` nilai |
| `MACD` | `long+signal-1` nilai (bawaan: 34 nilai) |
| `Bollinger` | `period` nilai (bawaan: 20 nilai) |
| `ATR` | `period+1` candle |
| `Seasonality` | 365 baris harian; bulan pertama/terakhir yang belum lengkap dibuang, bulan hilang dilewati |
| `AggregateWeekly` / `AggregateMonthly` / `AggregateYearly` | 1 candle; periode terakhir yang belum selesai tetap disertakan |
| `SupportResistance` | 10 minggu (default) |

Fungsi `*With` memakai syarat `long` atau `period` masing-masing.

## Error

```go
var (
    ErrNoData        = errors.New("chronos-calc: data kosong")
    ErrNotEnoughData = errors.New("chronos-calc: data tidak cukup")
    ErrInvalidPeriod = errors.New("chronos-calc: period tidak valid")
    ErrInvalidCandle = errors.New("chronos-calc: candle tidak valid")
    ErrInvalidOption = errors.New("chronos-calc: opsi tidak valid")
)
```

Contoh:

```go
if _, err := chronoscalc.EMATrend(candles); errors.Is(err, chronoscalc.ErrNotEnoughData) {
    // data belum cukup, tunggu candle berikutnya
}
```

## Test

```bash
gofmt -l .
go vet ./...
go test -race -count=1 ./...
```

Race test hanya dijalankan di CI (GitHub Actions), bukan lokal. Suite saat
ini: 63 fungsi test dengan 84 entri lulus termasuk subtest — rinciannya di
[docs/hasil-test.md](docs/hasil-test.md).

## Lisensi

MIT — lihat [LICENSE](LICENSE).
