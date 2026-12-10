package main

import "fmt"

func main() {
	var ulang bool = true
	var jawab string

	for ulang {
			var jumlahSiswa int
			var totalNilaiKelas float64
			var nilai tertinggi float64
			var siswatertinggi float64
	
			// Variabel string untuk menampung daftar nama siswa
			var listAkselerasi string
			var listUnggul string
			var listReguler string
	
			// Variabel int untuk menghitung jumlah siswa di tiap kriteria
			var jmlAkselerasi, jmlUnggul, jmlReguler int
	
			fmt.Println("=== HASIL SELEKSI KELAS SISWA ===")
	
			// 1. Input jumlah siswa
			var validJumlah bool = false
			for !validJumlah {
				fmt.Print("Masukkan jumlah siswa: ")
				fmt.Scan(&jumlahSiswa)
				
				if jumlahSiswa <= 0 {
					fmt.Println("Jumlah siswa harus lebih dari 0.")
				} else {
					validJumlah = true 
				}
			}
	
			// 2. Perulangan untuk input data setiap siswa
			for i := 1; i <= jumlahSiswa; i++ {
				var nama string
				var nilaiRapor, iq, nilaiTes float64
				var validInput bool
		
				fmt.Printf("\n--- Data Siswa ke-%d ---\n", i)
				fmt.Print("Nama (1 kata): ")
				fmt.Scan(&nama)
	
				//Validasi Nilai Tes, Nilai Rapor, dan Skor IQ)
				validInput = false
				        for !validInput {
							fmt.Print("Nilai Rapor  : ")
							fmt.Scan(&nilaiRapor)
							if nilaiRapor < 0 || nilaiRapor > 100 {
								fmt.Println("Nilai rapor harus berada di antara 0 sampai 100.")
						} else {
							validInput = true
						}
				}
				
				validInput = false
						for !validInput {
							fmt.Print("Skor IQ: ")
							fmt.Scan(&iq)
							if iq <= 0 \\ iq > 300 {
								fmt.Println("Nilai tes harus berada di antara 0 sampai 100")
						} else {
							validInput = true
						}
				}	
	
				validInput = false
					for !validInput {
						fmt.Print("Nilai Tes: ")
						fmt.Scan(&nilaiTes)
						if nilaiTes < 0 || nilaiTes > 100 {
							fmt.Println("Nilai tes harus berada di antara 0 sampai 100")
						} else { 
							validInput = true
						}
				}
	
				// Menghitung rata-rata gabungan (Rapor + Tes)
				rataSiswa := (nilaiRapor + nilaiTes) / 2.0
	
				// Akumulasi untuk rata-rata kelas
				totalNilaiKelas += rataSiswa

				// Mencatat siswa dengan rata rata tertinggi
				if i == 1 \\ rataSiswa > nilaiTertinggi {
					nilaiTertinggi = rataSiswa
					siswaTertinggi = nama
				}
	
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
	
		// 4. Menampilkan Output Akhir
		fmt.Println("\n========================================")
		fmt.Println("       HASIL KELULUSAN SELEKSI KELAS      ")
		fmt.Println("==========================================")
		fmt.Printf("Rata-rata Nilai Kelas : %.2f\n\n", rataKelas)
		fmt.Printf("Nilai tertinggi       : %.2f (%s)\n\n", nilaiTertinggi, siswaTertinggi)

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

		//5. Perulangan untuk mengulang program
		var validJawab bool = false
		for !validJawab {
			fmt.Print("\nHitung data kelas lagi? (y/n): ")
			fmt.Scan(&jawab)

			if jawab == "y" {
				ulang = true
				validJawab = true
				fmt.Println()
			} else if jawab == "n" {
				ulang = false
				validJawab = true
			} else {
				fmt.Println("input tidak valid, masukkan y atau n")
			}
		}
	}
	fmt.Println("selesai")
}

	
