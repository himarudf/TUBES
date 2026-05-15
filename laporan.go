package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// =============================================
// HITUNG SKOR KEBERLANJUTAN
// Rumus: 100 - (rata-rata dampak × 8)
// Skor 70+ = Hijau | 40-69 = Kuning | <40 = Merah
// =============================================

func hitungSkorKeberlanjutan() float64 {
	if len(daftarAktivitas) == 0 {
		return 0
	}
	total := 0
	for _, a := range daftarAktivitas {
		total += a.Dampak
	}
	avgDampak := float64(total) / float64(len(daftarAktivitas))
	skor := math.Max(0, 100-avgDampak*8)
	return math.Round(skor*10) / 10
}

func labelSkor(skor float64) string {
	if skor >= 70 {
		return "[HIJAU - Bagus!]"
	} else if skor >= 40 {
		return "[KUNING - Perlu Perbaikan]"
	}
	return "[MERAH - Perlu Tindakan Segera]"
}

// =============================================
// LAPORAN BULANAN
// =============================================

func laporanBulanan() {
	printHeader("LAPORAN BULANAN JEJAK KARBON")

	if len(daftarAktivitas) == 0 {
		fmt.Println("  [!] Belum ada data aktivitas.")
		input("\n  Tekan ENTER untuk kembali...")
		return
	}

	bulan := input("  Masukkan bulan (format YYYY-MM, kosong=bulan ini): ")
	if bulan == "" {
		bulan = time.Now().Format("2006-01")
	}

	// Filter aktivitas sesuai bulan
	var dataBulan []Aktivitas
	for _, a := range daftarAktivitas {
		if strings.HasPrefix(a.Tanggal, bulan) {
			dataBulan = append(dataBulan, a)
		}
	}

	fmt.Printf("\n  Laporan Bulan: %s\n", bulan)
	fmt.Println(garis("=", 60))

	if len(dataBulan) == 0 {
		fmt.Println("  [!] Tidak ada aktivitas pada bulan tersebut.")
		input("\n  Tekan ENTER untuk kembali...")
		return
	}

	// Hitung statistik
	totalEmisi := 0.0
	totalDampak := 0
	katMap := map[string]float64{}

	for _, a := range dataBulan {
		totalEmisi += a.Emisi
		totalDampak += a.Dampak
		katMap[a.Kategori] += a.Emisi
	}

	avgDampak := float64(totalDampak) / float64(len(dataBulan))
	skor := math.Max(0, 100-avgDampak*8)

	// Tampilkan ringkasan
	fmt.Printf("  Jumlah Aktivitas   : %d\n", len(dataBulan))
	fmt.Printf("  Total Emisi Karbon : %.2f kgCO2\n", totalEmisi)
	fmt.Printf("  Rata-rata Dampak   : %.1f/10\n", avgDampak)
	fmt.Printf("  Skor Keberlanjutan : %.0f/100 %s\n", skor, labelSkor(skor))

	// Grafik batang ASCII emisi per kategori
	fmt.Println("\n  Emisi per Kategori:")
	fmt.Println(garis("-", 55))

	type katEntry struct {
		nama  string
		emisi float64
	}
	var katList []katEntry
	for k, v := range katMap {
		katList = append(katList, katEntry{k, v})
	}
	sort.Slice(katList, func(i, j int) bool {
		return katList[i].emisi > katList[j].emisi
	})

	maxEmisi := katList[0].emisi
	for _, ke := range katList {
		bar := int(ke.emisi / maxEmisi * 20)
		fmt.Printf("  %-14s | %s %.2f kgCO2\n",
			ke.nama,
			strings.Repeat("█", bar)+strings.Repeat("░", 20-bar),
			ke.emisi,
		)
	}

	// Detail aktivitas bulan ini
	fmt.Println("\n  Detail Aktivitas Bulan Ini:")
	fmt.Println(garis("-", 60))
	printTabelAktivitas(dataBulan)

	// Rekomendasi otomatis berdasarkan kategori dominan
	fmt.Println("  Rekomendasi untuk Mengurangi Jejak Karbon:")
	fmt.Println(garis("-", 60))
	adaRek := false
	if katMap["Transportasi"] > 5 {
		fmt.Println("  * Gunakan angkutan umum atau sepeda untuk perjalanan sehari-hari.")
		adaRek = true
	}
	if katMap["Energi"] > 4 {
		fmt.Println("  * Matikan perangkat elektronik saat tidak digunakan, pakai lampu LED.")
		adaRek = true
	}
	if katMap["Makanan"] > 3 {
		fmt.Println("  * Kurangi konsumsi daging merah, perbanyak konsumsi protein nabati.")
		adaRek = true
	}
	if katMap["Belanja"] > 2 {
		fmt.Println("  * Prioritaskan produk lokal & ramah lingkungan, hindari fast fashion.")
		adaRek = true
	}
	if katMap["Sampah"] > 1 {
		fmt.Println("  * Terapkan 3R: Reduce, Reuse, Recycle — pisahkan sampah organik.")
		adaRek = true
	}
	if !adaRek || skor >= 70 {
		fmt.Println("  * Gaya hidup Anda sudah sangat ramah lingkungan! Pertahankan.")
	}

	input("\n  Tekan ENTER untuk kembali...")
}
