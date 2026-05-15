package main

// seedData mengisi program dengan data contoh
// supaya langsung bisa dicoba saat pertama dijalankan
func seedData() {
	daftarAktivitas = []Aktivitas{
		{nextID, "Daffa", "Berkendara Motor", "Transportasi", "2025-05-03", 3.2, 7, "Harian"},
		{nextID + 1, "Daffa", "Makan Daging", "Makanan", "2025-05-05", 5.0, 8, "Mingguan"},
		{nextID + 2, "Ari", "AC Menyala 8 Jam", "Energi", "2025-05-07", 4.1, 6, "Harian"},
		{nextID + 3, "Daffa", "Belanja Online", "Belanja", "2025-05-10", 1.5, 4, "Mingguan"},
		{nextID + 4, "Ari", "Buang Sampah Campur", "Sampah", "2025-05-12", 0.8, 3, "Harian"},
		{nextID + 5, "Daffa", "Naik Grab", "Transportasi", "2025-05-14", 2.0, 5, "Mingguan"},
		{nextID + 6, "Ari", "Masak Dengan Gas", "Energi", "2025-05-15", 1.2, 3, "Harian"},
	}
	nextID += 7
}
