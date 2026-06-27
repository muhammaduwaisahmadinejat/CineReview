package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Film struct {
	Judul     string
	Tahun     int
	Genre     string
	Deskripsi string
	Rating    float64
}

var daftarFilm []Film
var reader = bufio.NewReader(os.Stdin)

// ============================
// INPUT STRING
// ============================
func inputString(teks string) string {
	for {
		fmt.Print(teks)

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "" {
			fmt.Println("Input tidak boleh kosong!")
		} else {
			return input
		}
	}
}

// ============================
// INPUT INT
// ============================
func inputInt(teks string) int {
	for {
		input := inputString(teks)

		var angka int
		var sisa string

		jumlah, _ := fmt.Sscanf(input, "%d%s", &angka, &sisa)

		if jumlah != 1 {
			fmt.Println("Input harus berupa angka!")
		} else {
			return angka
		}
	}
}

// ============================
// INPUT RATING
// ============================
func inputRating(teks string) float64 {
	for {
		input := inputString(teks)

		var rating float64
		var sisa string

		jumlah, _ := fmt.Sscanf(input, "%f%s", &rating, &sisa)

		if jumlah != 1 {
			fmt.Println("Rating harus berupa angka!")
		} else if rating < 0 || rating > 10 {
			fmt.Println("Rating harus antara 0 sampai 10!")
		} else {
			return rating
		}
	}
}

// ============================
// TAMBAH FILM
// ============================
func tambahFilm() {
	var film Film

	fmt.Println("\n=== Tambah Film ===")

	film.Judul = inputString("Judul Film     : ")
	film.Tahun = inputInt("Tahun Rilis    : ")
	film.Genre = inputString("Genre          : ")
	film.Deskripsi = inputString("Deskripsi      : ")
	film.Rating = inputRating("Rating (0-10)  : ")

	daftarFilm = append(daftarFilm, film)

	fmt.Println("Film berhasil ditambahkan!")
}

// ============================
// TAMPILKAN FILM
// ============================
func tampilkanFilm() bool {
	fmt.Println("\n=== Daftar Film ===")

	if len(daftarFilm) == 0 {
		fmt.Println("Belum ada data film")
		return false
	}

	for i := 0; i < len(daftarFilm); i++ {
		fmt.Println("--------------------------")
		fmt.Println("Nomor      :", i+1)
		fmt.Println("Judul      :", daftarFilm[i].Judul)
		fmt.Println("Tahun      :", daftarFilm[i].Tahun)
		fmt.Println("Genre      :", daftarFilm[i].Genre)
		fmt.Println("Deskripsi  :", daftarFilm[i].Deskripsi)
		fmt.Println("Rating     :", daftarFilm[i].Rating)
	}

	return true
}

// ============================
// EDIT FILM
// ============================
func editFilm() {
	if !tampilkanFilm() {
		return
	}

	index := inputInt("\nMasukkan nomor film yang ingin diubah: ")

	index--

	if index < 0 || index >= len(daftarFilm) {
		fmt.Println("Nomor film tidak valid")
		return
	}

	fmt.Println("\n=== Edit Film ===")

	daftarFilm[index].Judul = inputString("Judul Baru     : ")
	daftarFilm[index].Tahun = inputInt("Tahun Baru     : ")
	daftarFilm[index].Genre = inputString("Genre Baru     : ")
	daftarFilm[index].Deskripsi = inputString("Deskripsi Baru : ")
	daftarFilm[index].Rating = inputRating("Rating Baru    : ")

	fmt.Println("Film berhasil diubah")
}

// ============================
// HAPUS FILM
// ============================
func hapusFilm() {
	if !tampilkanFilm() {
		return
	}

	index := inputInt("\nMasukkan nomor film yang ingin dihapus: ")

	index--

	if index < 0 || index >= len(daftarFilm) {
		fmt.Println("Nomor film tidak valid")
		return
	}

	daftarFilm = append(daftarFilm[:index], daftarFilm[index+1:]...)

	fmt.Println("Film berhasil dihapus")
}

// ============================
// SEQUENTIAL SEARCH
// ============================
func sequentialSearch() {
	if len(daftarFilm) == 0 {
		fmt.Println("\nData film masih kosong")
		return
	}

	keyword := inputString("\nMasukkan judul/genre yang dicari: ")

	found := false

	for i := 0; i < len(daftarFilm); i++ {
		if strings.EqualFold(daftarFilm[i].Judul, keyword) ||
			strings.EqualFold(daftarFilm[i].Genre, keyword) && daftarFilm[i].Tahun > 2005 {

			fmt.Println("\nFilm ditemukan")
			fmt.Println("Judul       :", daftarFilm[i].Judul)
			fmt.Println("Tahun Rilis :", daftarFilm[i].Tahun)
			fmt.Println("Genre       :", daftarFilm[i].Genre)
			fmt.Println("Deskripsi   :", daftarFilm[i].Deskripsi)
			fmt.Println("Rating      :", daftarFilm[i].Rating)

			found = true
		}
	}

	if !found {
		fmt.Println("Film tidak ditemukan")
	}
}

// ============================
// INSERTION SORT JUDUL (Untuk Binary Search)
// ============================
func insertionSortJudul() {
	n := len(daftarFilm)

	for i := 1; i < n; i++ {
		temp := daftarFilm[i]
		j := i - 1

		for j >= 0 && strings.ToLower(daftarFilm[j].Judul) > strings.ToLower(temp.Judul) {
			daftarFilm[j+1] = daftarFilm[j]
			j--
		}

		daftarFilm[j+1] = temp
	}
}

// ============================
// BINARY SEARCH
// ============================
func binarySearch() {
	if len(daftarFilm) == 0 {
		fmt.Println("\nData film masih kosong")
		return
	}

	insertionSortJudul()

	target := inputString("\nMasukkan judul film: ")
	target = strings.ToLower(target)

	low := 0
	high := len(daftarFilm) - 1

	for low <= high {
		mid := (low + high) / 2
		judulTengah := strings.ToLower(daftarFilm[mid].Judul)

		if judulTengah == target {
			fmt.Println("\nFilm ditemukan")
			fmt.Println("Judul     :", daftarFilm[mid].Judul)
			fmt.Println("Tahun     :", daftarFilm[mid].Tahun)
			fmt.Println("Genre     :", daftarFilm[mid].Genre)
			fmt.Println("Deskripsi :", daftarFilm[mid].Deskripsi)
			fmt.Println("Rating    :", daftarFilm[mid].Rating)
			return
		}

		if judulTengah < target {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}

	fmt.Println("Film tidak ditemukan")
}

// ============================
// SELECTION SORT RATING
// ============================
func selectionSortRating() {
	if len(daftarFilm) == 0 {
		fmt.Println("\nData film masih kosong")
		return
	}

	n := len(daftarFilm)

	for i := 0; i < n-1; i++ {
		max := i

		for j := i + 1; j < n; j++ {
			if daftarFilm[j].Rating > daftarFilm[max].Rating {
				max = j
			}
		}

		daftarFilm[i], daftarFilm[max] = daftarFilm[max], daftarFilm[i]
	}

	fmt.Println("\nData berhasil diurutkan berdasarkan rating")
}

// ============================
// INSERTION SORT TAHUN
// ============================
func insertionSortTahun() {
	if len(daftarFilm) == 0 {
		fmt.Println("\nData film masih kosong")
		return
	}

	n := len(daftarFilm)

	for i := 1; i < n; i++ {
		temp := daftarFilm[i]
		j := i - 1

		for j >= 0 && daftarFilm[j].Tahun > temp.Tahun {
			daftarFilm[j+1] = daftarFilm[j]
			j--
		}

		daftarFilm[j+1] = temp
	}

	fmt.Println("\nData berhasil diurutkan berdasarkan tahun")
}

// ============================
// STATISTIK
// ============================
func statistikFilm() {
	if len(daftarFilm) == 0 {
		fmt.Println("\nBelum ada data film")
		return
	}

	genreCount := make(map[string]int)
	totalRating := 0.0

	for i := 0; i < len(daftarFilm); i++ {

		genreCount[daftarFilm[i].Genre]++
		totalRating += daftarFilm[i].Rating
	}

	fmt.Println("\n=== Statistik Genre ===")

	for genre, jumlah := range genreCount {
		fmt.Println(genre, ":", jumlah)
	}

	rata := totalRating / float64(len(daftarFilm))

	fmt.Printf("\nRata-rata Rating: %.2f\n", rata)
}

// ============================
// DATA AWAL
// ============================
func dataDummy() {
	daftarFilm = append(daftarFilm,
		Film{"Avengers", 2019, "Aksi", "Superhero", 9.2},
		Film{"Interstellar", 2014, "SciFi", "Space", 9.5},
		Film{"Frozen", 2013, "Animasi", "Disney", 8.5},
	)
}

// ============================
// MAIN MENU
// ============================
func main() {
	dataDummy()

	for {
		fmt.Println("\n============================")
		fmt.Println("       CINE REVIEW")
		fmt.Println("============================")
		fmt.Println("1. Tambah Film")
		fmt.Println("2. Tampilkan Film")
		fmt.Println("3. Edit Film")
		fmt.Println("4. Hapus Film")
		fmt.Println("5. Sequential Search Judul/Genre")
		fmt.Println("6. Binary Search Judul")
		fmt.Println("7. Selection Sort Rating")
		fmt.Println("8. Insertion Sort Tahun")
		fmt.Println("9. Statistik Film")
		fmt.Println("0. Keluar")

		pilihan := inputInt("Pilih menu: ")

		switch pilihan {
		case 1:
			tambahFilm()
		case 2:
			tampilkanFilm()
		case 3:
			editFilm()
		case 4:
			hapusFilm()
		case 5:
			sequentialSearch()
		case 6:
			binarySearch()
		case 7:
			selectionSortRating()
		case 8:
			insertionSortTahun()
		case 9:
			statistikFilm()
		case 0:
			fmt.Println("Terima kasih")
			return
		default:
			fmt.Println("Menu tidak tersedia")
		}
	}
}
