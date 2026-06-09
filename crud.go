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

	// Pilih kategori
	fmt.Println()
	a.Kategori = pilihKategori()

	// Pilih aktivitas dari referensi berdasarkan kategori
	fmt.Println()
	ref := pilihAktivitasDariReferensi(a.Kategori)

	if ref != nil {
		// Emisi dan dampak otomatis dari referensi
		a.Nama = ref.Nama
		a.Emisi = ref.Emisi
		a.Dampak = ref.Dampak
		fmt.Printf("\n  [INFO] Emisi otomatis: %.2f kgCO2 | Dampak: %d/10\n", a.Emisi, a.Dampak)
	} else {
		// Input manual jika memilih "Lainnya"
		a.Nama = input("  Nama Aktivitas (manual): ")
		a.Emisi = inputFloat("  Emisi Karbon (kgCO2): ")
		for {
			a.Dampak = inputInt("  Dampak Lingkungan (1-10): ")
			if a.Dampak >= 1 && a.Dampak <= 10 {
				break
			}
			fmt.Println("  [!] Dampak harus antara 1-10.")
		}
	}

	a.Tanggal = input("  Tanggal (YYYY-MM-DD, kosong=hari ini): ")
	if a.Tanggal == "" {
		a.Tanggal = time.Now().Format("2006-01-02")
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

	fmt.Print("  Ubah Aktivitas dari referensi? (y/n): ")
	if strings.ToLower(input("")) == "y" {
		fmt.Println()
		a.Kategori = pilihKategori()
		fmt.Println()
		ref := pilihAktivitasDariReferensi(a.Kategori)
		if ref != nil {
			a.Nama = ref.Nama
			a.Emisi = ref.Emisi
			a.Dampak = ref.Dampak
			fmt.Printf("  [INFO] Emisi otomatis: %.2f kgCO2 | Dampak: %d/10\n", a.Emisi, a.Dampak)
		} else {
			a.Nama = input("  Nama Aktivitas (manual): ")
			a.Emisi = inputFloat("  Emisi Karbon (kgCO2): ")
			for {
				a.Dampak = inputInt("  Dampak Lingkungan (1-10): ")
				if a.Dampak >= 1 && a.Dampak <= 10 {
					break
				}
			}
		}
	}

	if v := input("  Tanggal baru (YYYY-MM-DD): "); v != "" {
		a.Tanggal = v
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