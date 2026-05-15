package main

import (
	"fmt"
	"sort"
)

// =============================================
// SEQUENTIAL SEARCH - O(n)
// Memeriksa setiap elemen satu per satu dari awal
// =============================================

func sequentialSearch(kategori string) ([]Aktivitas, int) {
	var hasil []Aktivitas
	langkah := 0

	fmt.Println("\n  >> Proses Sequential Search:")
	fmt.Println("  >> Memeriksa setiap elemen dari awal hingga akhir...")
	fmt.Println()

	for _, a := range daftarAktivitas {
		langkah++
		cocok := a.Kategori == kategori
		status := "TIDAK COCOK"
		if cocok {
			status = "COCOK ✓"
			hasil = append(hasil, a)
		}
		fmt.Printf("     Langkah %2d: ID %-2d | %-20s | Kategori: %-14s -> %s\n",
			langkah, a.ID, a.Nama, a.Kategori, status)
	}

	return hasil, langkah
}

// =============================================
// BINARY SEARCH - O(log n)
// Data harus terurut dulu, lalu cari dengan bagi dua
// =============================================

func binarySearch(kategori string) ([]Aktivitas, int) {
	langkah := 0

	// Salin dan urutkan berdasarkan kategori (syarat binary search)
	sorted := make([]Aktivitas, len(daftarAktivitas))
	copy(sorted, daftarAktivitas)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Kategori < sorted[j].Kategori
	})

	fmt.Println("\n  >> Data diurutkan berdasarkan kategori (A-Z) terlebih dahulu.")
	fmt.Println("  >> Proses Binary Search:")
	fmt.Println()

	lo, hi := 0, len(sorted)-1
	foundIdx := -1

	for lo <= hi {
		langkah++
		mid := (lo + hi) / 2
		cmp := sorted[mid].Kategori

		fmt.Printf("     Langkah %2d: lo=%-2d hi=%-2d mid=%-2d -> Periksa '%s'\n",
			langkah, lo, hi, mid, cmp)

		if cmp == kategori {
			foundIdx = mid
			fmt.Printf("               -> COCOK di indeks %d! Kumpulkan semua kategori '%s'.\n", mid, kategori)
			break
		} else if cmp < kategori {
			fmt.Printf("               -> '%s' < '%s', geser lo ke kanan (lo = %d)\n", cmp, kategori, mid+1)
			lo = mid + 1
		} else {
			fmt.Printf("               -> '%s' > '%s', geser hi ke kiri (hi = %d)\n", cmp, kategori, mid-1)
			hi = mid - 1
		}
	}

	// Kumpulkan semua elemen dengan kategori yang sama di sekitar foundIdx
	var hasil []Aktivitas
	if foundIdx != -1 {
		l, r := foundIdx, foundIdx
		for l > 0 && sorted[l-1].Kategori == kategori {
			l--
		}
		for r < len(sorted)-1 && sorted[r+1].Kategori == kategori {
			r++
		}
		hasil = sorted[l : r+1]
	}

	return hasil, langkah
}

// =============================================
// MENU PENCARIAN
// =============================================

func menuPencarian() {
	printHeader("PENCARIAN AKTIVITAS")

	if len(daftarAktivitas) == 0 {
		fmt.Println("  [!] Belum ada data aktivitas.")
		input("\n  Tekan ENTER untuk kembali...")
		return
	}

	fmt.Println("  Pilih Algoritma Pencarian:")
	fmt.Println("    1. Sequential Search  (O(n)  - cocok untuk data kecil/tidak terurut)")
	fmt.Println("    2. Binary Search      (O(log n) - lebih cepat, butuh data terurut)")
	pilihan := inputInt("  Pilihan: ")

	fmt.Println()
	fmt.Println("  Pilih Kategori yang Dicari:")
	kategori := pilihKategori()

	var hasil []Aktivitas
	var langkah int

	switch pilihan {
	case 1:
		hasil, langkah = sequentialSearch(kategori)
		fmt.Printf("\n  >> Selesai. Total langkah: %d | Kompleksitas Waktu: O(n)\n", langkah)
	case 2:
		hasil, langkah = binarySearch(kategori)
		fmt.Printf("\n  >> Selesai. Total langkah: %d | Kompleksitas Waktu: O(log n)\n", langkah)
	default:
		fmt.Println("  [!] Pilihan tidak valid.")
		input("\n  Tekan ENTER untuk kembali...")
		return
	}

	fmt.Printf("\n  Hasil Pencarian Kategori '%s': %d data ditemukan\n", kategori, len(hasil))
	fmt.Println(garis("-", 60))
	if len(hasil) > 0 {
		printTabelAktivitas(hasil)
	} else {
		fmt.Println("  Tidak ada aktivitas dengan kategori tersebut.")
	}

	input("\n  Tekan ENTER untuk kembali...")
}
