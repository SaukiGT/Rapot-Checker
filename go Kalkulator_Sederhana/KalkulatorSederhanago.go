package main

import "fmt"

func main() {
	var jumlahSiswa int
	var totalNilaiKelas float64

	// Variabel string untuk menampung daftar nama siswa
	var listAkselerasi string
	var listUnggul string
	var listReguler string

	// Variabel int untuk menghitung jumlah siswa di tiap kriteria
	var jmlAkselerasi, jmlUnggul, jmlReguler int

	fmt.Println("=== PROJECT EDAN BKPP ===")

	// 1. Input jumlah siswa
	fmt.Print("Masukkan jumlah siswa: ")
	fmt.Scan(&jumlahSiswa)

	// Validasi jika jumlah siswa 0 atau negatif
	if jumlahSiswa <= 0 {
		fmt.Println("Jumlah siswa harus lebih dari 0.")
		return
	}

	// 2. Perulangan untuk input data setiap siswa
	for i := 1; i <= jumlahSiswa; i++ {
		var nama string
		var nilaiRapor, iq, nilaiTes float64

		fmt.Printf("\n--- Data Siswa ke-%d ---\n", i)
		fmt.Print("Nama (1 kata): ")
		fmt.Scan(&nama)
		fmt.Print("Nilai Rapor  : ")
		fmt.Scan(&nilaiRapor)
		fmt.Print("Skor IQ      : ")
		fmt.Scan(&iq)
		fmt.Print("Nilai Tes    : ")
		fmt.Scan(&nilaiTes)

		// Menghitung rata-rata gabungan (Rapor + Tes)
		rataSiswa := (nilaiRapor + nilaiTes) / 2.0

		// Akumulasi untuk rata-rata kelas
		totalNilaiKelas += rataSiswa

		// Pembagian kriteria kelulusan (tanpa append & len)
		if rataSiswa >= 90 && iq >= 130 {
			listAkselerasi += "   - " + nama + "\n"
			jmlAkselerasi++
		} else if rataSiswa >= 80 && iq >= 115 {
			listUnggul += "   - " + nama + "\n"
			jmlUnggul++
		} else {
			listReguler += "   - " + nama + "\n"
			jmlReguler++
		}
	}

	// 3. Menghitung rata-rata nilai keseluruhan kelas
	rataKelas := totalNilaiKelas / float64(jumlahSiswa)

	// Menampilkan Output Akhir
	fmt.Println("\n========================================")
	fmt.Println("       HASIL KELULUSAN EDAN BKPP        ")
	fmt.Println("========================================")
	fmt.Printf("Rata-rata Nilai Kelas : %.2f\n\n", rataKelas)

	fmt.Printf("1. Kriteria Akselerasi (%d siswa):\n", jmlAkselerasi)
	if jmlAkselerasi == 0 {
		fmt.Println("   (Tidak ada siswa)")
	} else {
		fmt.Print(listAkselerasi)
	}

	fmt.Printf("\n2. Kriteria Unggul (%d siswa):\n", jmlUnggul)
	if jmlUnggul == 0 {
		fmt.Println("   (Tidak ada siswa)")
	} else {
		fmt.Print(listUnggul)
	}

	fmt.Printf("\n3. Kriteria Reguler (%d siswa):\n", jmlReguler)
	if jmlReguler == 0 {
		fmt.Println("   (Tidak ada siswa)")
	} else {
		fmt.Print(listReguler)
	}
}
