package main

import "fmt"

// =============================================
// HELPER: ambil nilai berdasarkan basis urutan
// =============================================

func getNilai(a Aktivitas, byDampak bool) float64 {
	if byDampak {
		return float64(a.Dampak)
	}
	return float64(freqOrder[a.Frekuensi])
}

// =============================================
// SELECTION SORT - O(n²)
// Setiap iterasi: cari nilai MAX, tukar ke posisi i
// =============================================

func selectionSort(list []Aktivitas, byDampak bool) ([]Aktivitas, int) {
	a := make([]Aktivitas, len(list))
	copy(a, list)
	n := len(a)
	langkah := 0

	fmt.Println("\n  >> Proses Selection Sort (cari MAX, tukar ke posisi depan):")
	fmt.Println()

	for i := 0; i < n-1; i++ {
		maxIdx := i
		for j := i + 1; j < n; j++ {
			langkah++
			if getNilai(a[j], byDampak) > getNilai(a[maxIdx], byDampak) {
				maxIdx = j
			}
		}
		if maxIdx != i {
			a[i], a[maxIdx] = a[maxIdx], a[i]
			fmt.Printf("     Iterasi %d: Tukar posisi[%d] '%s' (nilai=%.0f) <-> posisi[%d] '%s' (nilai=%.0f)\n",
				i+1, i, a[maxIdx].Nama, getNilai(a[maxIdx], byDampak),
				maxIdx, a[i].Nama, getNilai(a[i], byDampak))
		} else {
			fmt.Printf("     Iterasi %d: Posisi[%d] '%s' sudah di tempat yang benar\n",
				i+1, i, a[i].Nama)
		}
	}

	return a, langkah
}

// =============================================
// INSERTION SORT - O(n²)
// Ambil elemen satu per satu, sisipkan ke posisi yang benar
// =============================================

func insertionSort(list []Aktivitas, byDampak bool) ([]Aktivitas, int) {
	a := make([]Aktivitas, len(list))
	copy(a, list)
	n := len(a)
	langkah := 0

	fmt.Println("\n  >> Proses Insertion Sort (ambil elemen, sisipkan ke posisi yang tepat):")
	fmt.Println()

	for i := 1; i < n; i++ {
		curr := a[i]
		j := i - 1
		fmt.Printf("     Ambil elemen ke-%d: '%s' (nilai=%.0f)\n", i, curr.Nama, getNilai(curr, byDampak))

		for j >= 0 && getNilai(a[j], byDampak) < getNilai(curr, byDampak) {
			langkah++
			fmt.Printf("       Geser '%s' dari posisi[%d] ke posisi[%d]\n", a[j].Nama, j, j+1)
			a[j+1] = a[j]
			j--
		}
		a[j+1] = curr
		fmt.Printf("       Sisipkan '%s' ke posisi[%d]\n", curr.Nama, j+1)
	}

	return a, langkah
}

// =============================================
// MENU PENGURUTAN
// =============================================

func menuPengurutan() {
	printHeader("PENGURUTAN AKTIVITAS")

	if len(daftarAktivitas) == 0 {
		fmt.Println("  [!] Belum ada data aktivitas.")
		input("\n  Tekan ENTER untuk kembali...")
		return
	}

	fmt.Println("  Pilih Algoritma Pengurutan:")
	fmt.Println("    1. Selection Sort  (O(n²) - pilih max tiap iterasi)")
	fmt.Println("    2. Insertion Sort  (O(n²) - sisipkan ke posisi yang tepat)")
	algo := inputInt("  Pilihan: ")

	fmt.Println("\n  Urutkan Berdasarkan:")
	fmt.Println("    1. Dampak Lingkungan (terbesar ke terkecil)")
	fmt.Println("    2. Frekuensi         (Harian > Mingguan > Bulanan > Jarang)")
	basis := inputInt("  Pilihan: ")

	byDampak := basis == 1
	label := "Dampak Lingkungan"
	if !byDampak {
		label = "Frekuensi"
	}

	var hasil []Aktivitas
	var langkah int

	switch algo {
	case 1:
		hasil, langkah = selectionSort(daftarAktivitas, byDampak)
		fmt.Printf("\n  >> Selesai. Total perbandingan: %d | Kompleksitas: O(n²)\n", langkah)
	case 2:
		hasil, langkah = insertionSort(daftarAktivitas, byDampak)
		fmt.Printf("\n  >> Selesai. Total pergeseran: %d | Kompleksitas: O(n²)\n", langkah)
	default:
		fmt.Println("  [!] Pilihan tidak valid.")
		input("\n  Tekan ENTER untuk kembali...")
		return
	}

	fmt.Printf("\n  Hasil Pengurutan Berdasarkan %s:\n", label)
	fmt.Println(garis("-", 60))
	printTabelAktivitas(hasil)

	input("\n  Tekan ENTER untuk kembali...")
}
