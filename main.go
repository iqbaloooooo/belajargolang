package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type Catatan struct {
	Judul   string `json:"judul"`
	Isi     string `json:"isi"`
	Tanggal string `json:"tanggal"`
}

func loadCatatan() []Catatan {
	data, err := os.ReadFile("catatan.json")
	if err != nil {
		return []Catatan{}
	}

	var list []Catatan
	json.Unmarshal(data, &list)
	return list
}

func saveCatatan(catatan []Catatan) {
	data, err := json.MarshalIndent(catatan, "", " ")
	if err != nil {
		fmt.Println("Gagal Encode JSON", err)
		return
	}

	err = os.WriteFile("catatan.json", data, 0644)
	if err != nil {
		fmt.Println("Gagal Menulis File", err)
		return
	}

	fmt.Println(">>Berhasil Menambahkan Catatan")

}

func main() {

	var pilihanAplikasi int64
	var aplikasi []string = []string{"Catatan", "Kalendar", "Pengaturan"}

	for { // <<< LOOP MENU UTAMA
		fmt.Println("Silahkan Pilih Nomor Aplikasi!")
		for i, v := range aplikasi {
			fmt.Printf("[%d] - [%s]\n", i, v)
		}
		fmt.Println("[9] - [Keluar Menu]")

		fmt.Print("Masukkan pilihan: ")
		fmt.Scanln(&pilihanAplikasi)

		switch pilihanAplikasi {
		case 0:
			menuCatatan()
		case 1:
			menuKalendar()
		case 2:
			menuPengaturan()
		case 9:
			fmt.Println(">> Anda memilih keluar ...")
			return // keluar dari program
		default:
			fmt.Println("404: Inputan Salah! Coba Lagi")
			// karena di dalam loop, otomatis kembali ke atas
		}

		fmt.Println() // biar sedikit ada jarak
	}
}

func menuCatatan() {
	var pilihanCatatan int

	for {
		fmt.Println(">>[APLIKASI MENU CATATAN]<<")
		time.Sleep(2 * time.Second)
		fmt.Println("[1] - Buat Catatan")
		fmt.Println("[2] - Lihat Catatan")
		fmt.Println("[0] - Kembali ke Menu Utama")

		fmt.Print("Silahkan Pilih Angka Menu Catatan:")
		fmt.Scanln(&pilihanCatatan)

		switch pilihanCatatan {
		case 1:
			//fmt.Println("Buat Catatan")
			buatCatatan() //fungsi buatCatatan
		case 2:
			lihatCatatan()
			//fmt.Println("Lihat Catatan")
		case 0:
			fmt.Println("Kembali ke Menu Utama")
			return
		default:
			fmt.Println("404 Tidak ada Pilihan!!")
		}
	}
}

func buatCatatan() {
	fmt.Println(">>[MEMBUAT CATATAN]<<")
	reader := bufio.NewReader(os.Stdin)
	time.Sleep(1 * time.Second)

	fmt.Print("Masukan Judul Catatan:")
	judul, _ := reader.ReadString('\n')

	fmt.Print("Masukan Isi Catatan:")
	isi, _ := reader.ReadString('\n')

	fmt.Println("MEMPROSES ... ")
	time.Sleep(3 * time.Second)
	//fmt.Println("Isi :", isi)

	catatanBaru := Catatan{
		Judul:   judul,
		Isi:     isi,
		Tanggal: time.Now().Format("2006-01-02 15:04:05"),
	}

	list := loadCatatan()

	list = append(list, catatanBaru)
	saveCatatan(list)
	fmt.Println(">> Catatan Berhasil Dibuat!")
	time.Sleep(1 * time.Second)
}

func lihatCatatan() {
	fmt.Println(">>[DAFTAR CATATAN]<<")
	time.Sleep(2 * time.Second)
	list := loadCatatan()

	if len(list) == 0 {
		fmt.Println(">>Tidak ada catatan")
		time.Sleep(1 * time.Second)
		return
	}

	for index, daftar := range list {
		fmt.Println("=====================")
		fmt.Printf("Catatan [%d]:\n", index+1)
		fmt.Println("Judul:", daftar.Judul)
		fmt.Println("Isi: ", daftar.Isi)
	}
	fmt.Println("=====================")
	time.Sleep(2 * time.Second)
}

// MENU PENGATURAN
func menuPengaturan() {
	fmt.Println("COMING SOON")
}

// MENU KALENDAR
func menuKalendar() {
	fmt.Println("COMING SOON")
}
