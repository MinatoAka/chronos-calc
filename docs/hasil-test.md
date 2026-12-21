# Hasil Test

Jejak suite test per rilis. Angka adalah hasil eksekusi nyata pada tanggal
tercatat; perubahan perilaku di luar kasus uji tidak tercakup oleh angka ini.

## v2.3.0 — 2026-12-21

- Lingkungan lokal: Go 1.26.8 linux/arm64 (Termux). Race detector tidak
  dijalankan lokal (tidak andal di Termux/ARM); race hanya lewat GitHub
  Actions workflow `Go CI` (`go test -race -count=1 ./...`).
- Hasil lokal: `gofmt -l .` bersih, `go vet ./...` lulus, `go build ./...`
  lulus, `go test -count=1 ./...` lulus.
- Ukuran suite: 63 fungsi test, 84 entri `--- PASS` termasuk subtest
  (sebelum v2.3.0: 55 fungsi test).
- Cakupan baru v2.3.0 (8 fungsi test):
  - `TestRSI`/`TestRSIErrors` — RSI Wilder: naik 100, turun 0, datar 50,
    seri campuran terhadap referensi independen (64,83896064236046), error
    period/data kurang/non-finite.
  - `TestMACD`/`TestMACDErors` — MACD/Signal/Histogram terhadap referensi
    independen, batas data minimum 34 nilai untuk bawaan 12/26/9, error
    `short>=long`, period 0, dan non-finite.
  - `TestBollinger`/`TestBollingerErrors` — band 1..20 (tengah 10,5; atas
    22,032562594670796; bawah −1,032562594670796), seri datar, error deviasi
    tidak valid/data kurang/non-finite.
  - `TestATR`/`TestATRErrors` — ATR Wilder terhadap referensi independen
    (3,2755102040816326), True Range konstan 20, error period/data
    kurang/candle tidak valid.
