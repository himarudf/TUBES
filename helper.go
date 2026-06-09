package main

import (
	"fmt"
	"strconv"
	"strings"
)

// =============================================
// INPUT HELPER
// =============================================

func input(prompt string) string {
	fmt.Print(prompt)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

func inputInt(prompt string) int {
	for {
		s := input(prompt)
		n, err := strconv.Atoi(s)
		if err == nil {
			return n
		}
		fmt.Println("  [!] Masukkan angka yang valid.")
	}
}

func inputFloat(prompt string) float64 {
	for {
		s := input(prompt)
		f, err := strconv.ParseFloat(s, 64)
		if err == nil {
			return f
		}
		fmt.Println("  [!] Masukkan angka desimal yang valid.")
	}
}

// =============================================
// DISPLAY HELPER
// =============================================

func clearScreen() {
	fmt.Print("\033[H\033[2J")
}

func garis(char string, n int) string {
	return strings.Repeat(char, n)
}

func printHeader(judul string) {
	fmt.Println()
	fmt.Println(garis("=", 60))
	pad := (58 - len(judul)) / 2
	fmt.Printf("|%s%s%s|\n",
		strings.Repeat(" ", pad),
		judul,
		strings.Repeat(" ", 58-pad-len(judul)),
	)
	fmt.Println(garis("=", 60))
}

func printAktivitas(a Aktivitas) {
	fmt.Printf("  ID       : %d\n", a.ID)
	fmt.Printf("  Pengguna : %s\n", a.NamaPengguna)
	fmt.Printf("  Aktivitas: %s\n", a.Nama)
	fmt.Printf("  Kategori : %s\n", a.Kategori)
	fmt.Printf("  Tanggal  : %s\n", a.Tanggal)
	fmt.Printf("  Emisi    : %.2f kgCO2\n", a.Emisi)
	fmt.Printf("  Dampak   : %d/10\n", a.Dampak)
	fmt.Printf("  Frekuensi: %s\n", a.Frekuensi)
	fmt.Println(garis("-", 60))
}

func printTabelAktivitas(list []Aktivitas) {
	if len(list) == 0 {
		fmt.Println("  [!] Tidak ada data aktivitas.")
		return
	}
	fmt.Printf("  %-4s %-12s %-18s %-12s %-10s %-8s %-7s %-9s\n",
		"ID", "Pengguna", "Aktivitas", "Kategori", "Tanggal", "Emisi", "Dampak", "Frekuensi")
	fmt.Println(garis("-", 90))
	for _, a := range list {
		nama := a.Nama
		if len(nama) > 17 {
			nama = nama[:14] + "..."
		}
		fmt.Printf("  %-4d %-12s %-18s %-12s %-10s %-8.2f %-7d %-9s\n",
			a.ID, a.NamaPengguna, nama, a.Kategori, a.Tanggal, a.Emisi, a.Dampak, a.Frekuensi)
	}
	fmt.Println(garis("-", 90))
}

// =============================================
// PILIHAN ENUM HELPER
// =============================================

func pilihKategori() string {
	kategoriList := []string{"Transportasi", "Energi", "Makanan", "Belanja", "Sampah"}
	fmt.Println("  Pilih Kategori:")
	for i, k := range kategoriList {
		fmt.Printf("    %d. %s\n", i+1, k)
	}
	for {
		n := inputInt("  Pilihan (1-5): ")
		if n >= 1 && n <= 5 {
			return kategoriList[n-1]
		}
		fmt.Println("  [!] Pilih antara 1-5.")
	}
}

func pilihFrekuensi() string {
	freqList := []string{"Harian", "Mingguan", "Bulanan", "Jarang"}
	fmt.Println("  Pilih Frekuensi:")
	for i, f := range freqList {
		fmt.Printf("    %d. %s\n", i+1, f)
	}
	for {
		n := inputInt("  Pilihan (1-4): ")
		if n >= 1 && n <= 4 {
			return freqList[n-1]
		}
		fmt.Println("  [!] Pilih antara 1-4.")
	}
}

// =============================================
// PILIH AKTIVITAS DARI REFERENSI
// =============================================

func pilihAktivitasDariReferensi(kategori string) *AktivitasReferensi {
	daftar := referensiAktivitas[kategori]

	fmt.Printf("  Pilih Aktivitas (%s):\n", kategori)
	for i, r := range daftar {
		if r.Emisi < 0 {
			fmt.Printf("    %2d. %-40s | Emisi: %+.2f kgCO2 | Dampak: %d/10 (positif!)\n",
				i+1, r.Nama, r.Emisi, r.Dampak)
		} else {
			fmt.Printf("    %2d. %-40s | Emisi: %.2f kgCO2  | Dampak: %d/10\n",
				i+1, r.Nama, r.Emisi, r.Dampak)
		}
	}
	fmt.Printf("    %2d. Lainnya (input manual)\n", len(daftar)+1)

	for {
		n := inputInt(fmt.Sprintf("  Pilihan (1-%d): ", len(daftar)+1))
		if n >= 1 && n <= len(daftar) {
			ref := daftar[n-1]
			return &ref
		}
		if n == len(daftar)+1 {
			return nil // input manual
		}
		fmt.Printf("  [!] Pilih antara 1-%d.\n", len(daftar)+1)
	}
}
