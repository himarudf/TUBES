package main

import (
	"fmt"
	"strings"
	"time"
)

// =============================================
// TAMBAH AKTIVITAS
// =============================================

func tambahAktivitas() {
	printHeader("TAMBAH AKTIVITAS")

	a := Aktivitas{}
	a.ID = nextID
	nextID++

	a.NamaPengguna = input("  Nama Pengguna : ")
	a.Nama = input("  Nama Aktivitas: ")

	fmt.Println()
	a.Kategori = pilihKategori()

	a.Tanggal = input("  Tanggal (YYYY-MM-DD, kosong=hari ini): ")
	if a.Tanggal == "" {
		a.Tanggal = time.Now().Format("2006-01-02")
	}

	a.Emisi = inputFloat("  Emisi Karbon (kgCO2): ")

	for {
		a.Dampak = inputInt("  Dampak Lingkungan (1-10): ")
		if a.Dampak >= 1 && a.Dampak <= 10 {
			break
		}
		fmt.Println("  [!] Dampak harus antara 1-10.")
	}

	fmt.Println()
	a.Frekuensi = pilihFrekuensi()

	daftarAktivitas = append(daftarAktivitas, a)
	fmt.Printf("\n  [OK] Aktivitas '%s' berhasil ditambahkan! (ID: %d)\n", a.Nama, a.ID)
	input("\n  Tekan ENTER untuk kembali...")
}

// =============================================
// LIHAT SEMUA AKTIVITAS
// =============================================

func lihatAktivitas() {
	printHeader("DAFTAR AKTIVITAS")
	printTabelAktivitas(daftarAktivitas)
	input("\n  Tekan ENTER untuk kembali...")
}

// =============================================
// UBAH AKTIVITAS
// =============================================

func ubahAktivitas() {
	printHeader("UBAH AKTIVITAS")
	printTabelAktivitas(daftarAktivitas)

	if len(daftarAktivitas) == 0 {
		input("\n  Tekan ENTER untuk kembali...")
		return
	}

	id := inputInt("\n  Masukkan ID yang ingin diubah: ")
	idx := cariIdxByID(id)

	if idx == -1 {
		fmt.Println("  [!] ID tidak ditemukan.")
		input("\n  Tekan ENTER untuk kembali...")
		return
	}

	a := &daftarAktivitas[idx]
	fmt.Printf("\n  Data saat ini: %s | %s | %.2f kgCO2 | Dampak %d/10\n",
		a.NamaPengguna, a.Nama, a.Emisi, a.Dampak)
	fmt.Println("  (Kosongkan field untuk tidak mengubah)")

	if v := input("\n  Nama Pengguna baru: "); v != "" {
		a.NamaPengguna = v
	}
	if v := input("  Nama Aktivitas baru: "); v != "" {
		a.Nama = v
	}

	fmt.Print("  Ubah Kategori? (y/n): ")
	if strings.ToLower(input("")) == "y" {
		a.Kategori = pilihKategori()
	}

	if v := input("  Tanggal baru (YYYY-MM-DD): "); v != "" {
		a.Tanggal = v
	}

	fmt.Print("  Ubah Emisi? (y/n): ")
	if strings.ToLower(input("")) == "y" {
		a.Emisi = inputFloat("  Emisi baru (kgCO2): ")
	}

	fmt.Print("  Ubah Dampak? (y/n): ")
	if strings.ToLower(input("")) == "y" {
		for {
			a.Dampak = inputInt("  Dampak baru (1-10): ")
			if a.Dampak >= 1 && a.Dampak <= 10 {
				break
			}
			fmt.Println("  [!] Dampak harus antara 1-10.")
		}
	}

	fmt.Print("  Ubah Frekuensi? (y/n): ")
	if strings.ToLower(input("")) == "y" {
		a.Frekuensi = pilihFrekuensi()
	}

	fmt.Printf("\n  [OK] Aktivitas ID %d berhasil diubah!\n", id)
	input("\n  Tekan ENTER untuk kembali...")
}

// =============================================
// HAPUS AKTIVITAS
// =============================================

func hapusAktivitas() {
	printHeader("HAPUS AKTIVITAS")
	printTabelAktivitas(daftarAktivitas)

	if len(daftarAktivitas) == 0 {
		input("\n  Tekan ENTER untuk kembali...")
		return
	}

	id := inputInt("\n  Masukkan ID yang ingin dihapus: ")
	idx := cariIdxByID(id)

	if idx == -1 {
		fmt.Println("  [!] ID tidak ditemukan.")
		input("\n  Tekan ENTER untuk kembali...")
		return
	}

	fmt.Printf("  Hapus aktivitas '%s'? (y/n): ", daftarAktivitas[idx].Nama)
	if strings.ToLower(input("")) != "y" {
		fmt.Println("  [!] Penghapusan dibatalkan.")
		input("\n  Tekan ENTER untuk kembali...")
		return
	}

	daftarAktivitas = append(daftarAktivitas[:idx], daftarAktivitas[idx+1:]...)
	fmt.Printf("\n  [OK] Aktivitas ID %d berhasil dihapus!\n", id)
	input("\n  Tekan ENTER untuk kembali...")
}

// =============================================
// HELPER INTERNAL
// =============================================

func cariIdxByID(id int) int {
	for i, a := range daftarAktivitas {
		if a.ID == id {
			return i
		}
	}
	return -1
}
