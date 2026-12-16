package main

import (
	"bufio"
	"fmt"
	"os"
	"unicode"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	var ulang bool = true
	var jawab string

	for ulang {
		var jumlahSiswa int
		var totalNilaiKelas float64
		var nilaiTertinggi float64
		var siswaTertinggi string
		var batal bool = false // Penanda jika terjadi kesalahan input yang memicu break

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
			scanner.Scan()
			_, err := fmt.Sscan(scanner.Text(), &jumlahSiswa)

			if err != nil || jumlahSiswa <= 0 {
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
			fmt.Print("Nama         : ")
			scanner.Scan()
			nama = scanner.Text()

			// Validasi Nama: Mengizinkan huruf dan spasi, minimal 1 huruf
			adaHuruf := false
			for _, karakter := range nama {
				if unicode.IsLetter(karakter) {
					adaHuruf = true
				} else if karakter != ' ' {
					batal = true
					break
				}
			}
			if batal || !adaHuruf {
				fmt.Println("[WARNING] Kesalahan input: Nama hanya boleh berisi huruf dan spasi! Proses dihentikan.")
				break
			}

			// Validasi Nilai Rapor
			validInput = false
			for !validInput {
				fmt.Print("Nilai Rapor  : ")
				scanner.Scan()
				if _, err := fmt.Sscan(scanner.Text(), &nilaiRapor); err != nil {
					fmt.Println("Input harus berupa angka. Silakan masukkan ulang.")
					continue
				}

				if nilaiRapor < 0 {
					fmt.Println("[WARNING] Kesalahan input: Nilai rapor tidak boleh di bawah 0! Proses dihentikan.")
					batal = true
					break
				} else if nilaiRapor > 100 {
					fmt.Println("Nilai rapor maksimal 100. Silakan masukkan ulang.")
				} else {
					validInput = true
				}
			}
			if batal {
				break
			}

			// Validasi Skor IQ
			validInput = false
			for !validInput {
				fmt.Print("Skor IQ      : ")
				scanner.Scan()
				if _, err := fmt.Sscan(scanner.Text(), &iq); err != nil {
					fmt.Println("Input harus berupa angka. Silakan masukkan ulang.")
					continue
				}

				if iq < 0 {
					fmt.Println("[WARNING] Kesalahan input: Skor IQ tidak boleh di bawah 0! Proses dihentikan.")
					batal = true
					break
				} else if iq == 0 || iq > 300 {
					fmt.Println("Skor IQ harus berada di antara 1 sampai 300. Silakan masukkan ulang.")
				} else {
					validInput = true
				}
			}
			if batal {
				break
			}

			// Validasi Nilai Tes
			validInput = false
			for !validInput {
				fmt.Print("Nilai Tes    : ")
				scanner.Scan()
				if _, err := fmt.Sscan(scanner.Text(), &nilaiTes); err != nil {
					fmt.Println("Input harus berupa angka. Silakan masukkan ulang.")
					continue
				}

				if nilaiTes < 0 {
					fmt.Println("[WARNING] Kesalahan input: Nilai tes tidak boleh di bawah 0! Proses dihentikan.")
					batal = true
					break
				} else if nilaiTes > 100 {
					fmt.Println("Nilai tes maksimal 100. Silakan masukkan ulang.")
				} else {
					validInput = true
				}
			}
			if batal {
				break
			}

			// Menghitung rata-rata gabungan (Rapor + Tes)
			rataSiswa := (nilaiRapor + nilaiTes) / 2.0

			// Akumulasi untuk rata-rata kelas
			totalNilaiKelas += rataSiswa

			// Mencatat siswa dengan rata-rata tertinggi (termasuk jika nilai kembar)
			if i == 1 || rataSiswa > nilaiTertinggi {
				nilaiTertinggi = rataSiswa
				siswaTertinggi = nama
			} else if rataSiswa == nilaiTertinggi {
				siswaTertinggi += ", " + nama
			}

			// Pembagian kriteria kelulusan dengan pemisah koma
			if rataSiswa >= 90 && iq >= 130 {
				if listAkselerasi == "" {
					listAkselerasi = nama
				} else {
					listAkselerasi += ", " + nama
				}
				jmlAkselerasi++
			} else if rataSiswa >= 80 && iq >= 115 {
				if listUnggul == "" {
					listUnggul = nama
				} else {
					listUnggul += ", " + nama
				}
				jmlUnggul++
			} else {
				if listReguler == "" {
					listReguler = nama
				} else {
					listReguler += ", " + nama
				}
				jmlReguler++
			}
		}

		// Hanya tampilkan hasil akhir jika proses input tidak dibatalkan (tidak kena break)
		if !batal {
			// 3. Menghitung rata-rata nilai keseluruhan kelas
			rataKelas := totalNilaiKelas / float64(jumlahSiswa)

			// 4. Menampilkan Output Akhir
			fmt.Println("\n==========================================")
			fmt.Println("       HASIL KELULUSAN SELEKSI KELAS      ")
			fmt.Println("==========================================")
			fmt.Printf("Rata-rata Nilai Kelas : %.2f\n", rataKelas)
			fmt.Printf("Nilai tertinggi       : %.2f (%s)\n\n", nilaiTertinggi, siswaTertinggi)

			fmt.Printf("1. Kriteria Akselerasi (%d siswa):\n", jmlAkselerasi)
			if jmlAkselerasi == 0 {
				fmt.Println("   (Tidak ada siswa)")
			} else {
				fmt.Printf("   %s\n", listAkselerasi)
			}

			fmt.Printf("\n2. Kriteria Unggul (%d siswa):\n", jmlUnggul)
			if jmlUnggul == 0 {
				fmt.Println("   (Tidak ada siswa)")
			} else {
				fmt.Printf("   %s\n", listUnggul)
			}

			fmt.Printf("\n3. Kriteria Reguler (%d siswa):\n", jmlReguler)
			if jmlReguler == 0 {
				fmt.Println("   (Tidak ada siswa)")
			} else {
				fmt.Printf("   %s\n", listReguler)
			}
		}

		// 5. Perulangan untuk mengulang program
		var validJawab bool = false
		for !validJawab {
			fmt.Print("\nHitung data kelas lagi? (y/n): ")
			scanner.Scan()
			jawab = scanner.Text()

			if jawab == "y" || jawab == "Y" {
				ulang = true
				validJawab = true
				fmt.Println()
			} else if jawab == "n" || jawab == "N" {
				ulang = false
				validJawab = true
			} else {
				fmt.Println("Input tidak valid, masukkan y atau n.")
			}
		}
	}

	fmt.Println("Selesai.")
}
