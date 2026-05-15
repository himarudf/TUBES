package main

import (
	"fmt"
	"os"
)

// =============================================
// MENU UTAMA
// =============================================

func menuUtama() {
	for {
		clearScreen()
		skor := hitungSkorKeberlanjutan()

		fmt.Println(garis("=", 60))
		fmt.Println("|         ECOTRACK - PELACAK GAYA HIDUP HIJAU         |")
		fmt.Println(garis("=", 60))
		fmt.Printf("  Total Aktivitas : %d | Skor Keberlanjutan: %.0f/100 %s\n",
			len(daftarAktivitas), skor, labelSkor(skor))
		fmt.Println(garis("-", 60))
		fmt.Println("  MENU UTAMA:")
		fmt.Println("    1. Lihat Semua Aktivitas")
		fmt.Println("    2. Tambah Aktivitas")
		fmt.Println("    3. Ubah Aktivitas")
		fmt.Println("    4. Hapus Aktivitas")
		fmt.Println("    5. Pencarian  (Sequential Search & Binary Search)")
		fmt.Println("    6. Pengurutan (Selection Sort & Insertion Sort)")
		fmt.Println("    7. Laporan Bulanan Jejak Karbon")
		fmt.Println("    0. Keluar")
		fmt.Println(garis("=", 60))

		pilihan := inputInt("  Pilih menu: ")

		switch pilihan {
		case 1:
			lihatAktivitas()
		case 2:
			tambahAktivitas()
		case 3:
			ubahAktivitas()
		case 4:
			hapusAktivitas()
		case 5:
			menuPencarian()
		case 6:
			menuPengurutan()
		case 7:
			laporanBulanan()
		case 0:
			fmt.Println("\n  Terima kasih sudah peduli lingkungan!")
			fmt.Println("  Sampai jumpa!\n")
			os.Exit(0)
		default:
			fmt.Println("  [!] Menu tidak valid, coba lagi.")
			input("  Tekan ENTER untuk melanjutkan...")
		}
	}
}

// =============================================
// ENTRY POINT
// =============================================

func main() {
	seedData()
	menuUtama()
}
