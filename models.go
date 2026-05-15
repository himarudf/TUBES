package main

import (
	"bufio"
	"os"
)

// =============================================
// STRUCT DATA UTAMA
// =============================================

type Aktivitas struct {
	ID           int
	NamaPengguna string
	Nama         string
	Kategori     string
	Tanggal      string
	Emisi        float64 // kgCO2
	Dampak       int     // 1-10
	Frekuensi    string
}

// =============================================
// VARIABEL GLOBAL
// =============================================

var (
	daftarAktivitas []Aktivitas
	nextID          = 1
	scanner         = bufio.NewScanner(os.Stdin)
)

// Urutan prioritas frekuensi untuk pengurutan
var freqOrder = map[string]int{
	"Harian":   4,
	"Mingguan": 3,
	"Bulanan":  2,
	"Jarang":   1,
}
