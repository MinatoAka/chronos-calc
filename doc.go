// Package chronoscalc menyediakan perhitungan indikator teknikal sederhana
// untuk data OHLCV: SMA, EMA, seasonality bulanan, agregasi candle harian
// menjadi mingguan/bulanan/tahunan, dan support/resistance mingguan.
//
// Semua fungsi analisis menerima []Candle, menyortir salinan input, dan tidak
// pernah mengubah slice milik caller. Data yang tidak valid (tanggal kosong,
// harga NaN/Inf, atau OHLC tidak konsisten) ditolak dengan error, bukan
// menghasilkan angka palsu.
package chronoscalc
