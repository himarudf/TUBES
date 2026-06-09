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

// AktivitasReferensi adalah daftar aktivitas umum beserta
// estimasi emisi karbon dan dampak lingkungannya
type AktivitasReferensi struct {
	Nama   string
	Emisi  float64 // kgCO2 per kejadian
	Dampak int     // 1-10
}

// =============================================
// DATABASE REFERENSI EMISI KARBON
// Estimasi berdasarkan: Our World in Data, IPCC, Carbon Trust
// =============================================

var referensiAktivitas = map[string][]AktivitasReferensi{
	"Transportasi": {
		{"Motor (per 10 km)", 0.55, 5},
		{"Mobil Pribadi (per 10 km)", 1.80, 7},
		{"Grab/Taksi Online (per 10 km)", 1.60, 6},
		{"Bus Kota (per 10 km)", 0.18, 2},
		{"Kereta/KRL (per 10 km)", 0.04, 1},
		{"Ojek Online (per 10 km)", 0.58, 5},
		{"Penerbangan Domestik (per penerbangan)", 90.0, 10},
		{"Penerbangan Internasional (per penerbangan)", 250.0, 10},
	},
	"Energi": {
		{"AC Menyala 1 Jam", 0.50, 5},
		{"AC Menyala 8 Jam", 4.00, 8},
		{"Lampu 10 Watt (per hari)", 0.05, 1},
		{"TV Menyala 4 Jam", 0.20, 2},
		{"Komputer/Laptop 8 Jam", 0.30, 3},
		{"Mesin Cuci (per siklus)", 0.60, 4},
		{"Kulkas (per hari)", 0.25, 2},
		{"Setrika (per jam)", 0.55, 4},
		{"Charger Kendaraan Listrik", 1.20, 3},
	},
	"Makanan": {
		{"Makan Daging Sapi (per porsi)", 3.30, 8},
		{"Makan Daging Ayam (per porsi)", 0.70, 4},
		{"Makan Ikan (per porsi)", 0.40, 3},
		{"Makan Vegetarian (per porsi)", 0.20, 2},
		{"Makan Vegan (per porsi)", 0.10, 1},
		{"Minum Susu Sapi (per gelas)", 0.28, 3},
		{"Kopi (per cangkir)", 0.07, 1},
		{"Fast Food (per meal)", 2.50, 6},
		{"Makanan Impor (per porsi)", 1.50, 5},
	},
	"Belanja": {
		{"Belanja Pakaian Baru", 5.50, 7},
		{"Belanja Online (per paket)", 1.20, 4},
		{"Belanja Elektronik (per item)", 150.0, 10},
		{"Belanja di Supermarket (per kunjungan)", 0.80, 3},
		{"Belanja Produk Lokal (per item)", 0.30, 2},
		{"Belanja Produk Impor (per item)", 2.50, 6},
		{"Fast Fashion (per item)", 8.00, 8},
	},
	"Sampah": {
		{"Buang Sampah Campur (per hari)", 0.80, 6},
		{"Sampah Plastik Tidak Didaur Ulang (per hari)", 1.20, 7},
		{"Sampah Organik Tidak Dikompos (per hari)", 0.50, 4},
		{"Membakar Sampah (per kejadian)", 3.50, 9},
		{"Daur Ulang Sampah (per hari)", -0.20, 1},
		{"Komposting Sampah Organik (per hari)", -0.10, 1},
	},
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