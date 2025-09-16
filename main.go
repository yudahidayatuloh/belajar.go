package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strings"
)


// -------------------- DATA SISWA --------------------
type Siswa struct {
	Nama  string
	NIS   int32
	Kelas string
	Foto  string
	Warna string
}

type Jurusan struct {
	NamaJ string
	Dek   string
	Foto  string
	Warna string
}


type IsiCard struct {
	Judul      string
	Huntu      string
	SemuaSiswa []Siswa
}

type IsiJurusan struct {
	Judul   string
	SemuaIJ []Jurusan
}

// -------------------- HANDLER --------------------
func handlerIndex(w http.ResponseWriter, r *http.Request) {
	// kasih warna otomatis ke siswa
	for i := range datadiriSiswa {
		datadiriSiswa[i].Warna = getWarna(datadiriSiswa[i].Kelas)
	}
	for i := range dataJurusan {
		dataJurusan[i].Warna = getWarna(dataJurusan[i].NamaJ)
	}

	// kirim data ke template
	page := struct {
		Title    string
		Siswa    []Siswa
		Jurusan  []Jurusan
		JumlahSiswa int
		JumlahJurusan int
	}{
		Title:   "Data SMKN 4",
		Siswa:   datadiriSiswa,
		Jurusan: dataJurusan,
		JumlahSiswa: len(datadiriSiswa),
		JumlahJurusan: len(dataJurusan),
	}

	tmpl, err := template.ParseFiles("index.html")
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, page)
}


func getWarna(kelas string) string {
	kelas = strings.ToUpper(kelas)
	if strings.Contains(kelas, "RPL") {
		return "success"
	} else if strings.Contains(kelas, "TJKT") {
		return "info"
	} else if strings.Contains(kelas, "TSM") {
		return "danger"
	} else if strings.Contains(kelas, "DKV") {
		return "warning"
	} else if strings.Contains(kelas, "TOI") {
		return "black"
	}
	return "secondary"
}

var datadiriSiswa = []Siswa{
	{"Budi Santoso", 12345, "XII RPL", "https://web-smkn4.vercel.app/_nuxt/kepsek.CH_tLClX.png", ""},
	{"Ani Lestari", 67890, "XI TJKT", "https://web-smkn4.vercel.app/_nuxt/kepsek.CH_tLClX.png", ""},
	{"Citra Dewi", 54321, "XII TSM", "https://web-smkn4.vercel.app/_nuxt/kepsek.CH_tLClX.png", ""},
	{"Rina Saputri", 11111, "XII DKV", "https://web-smkn4.vercel.app/_nuxt/kepsek.CH_tLClX.png", ""},
	{"Dedi Firmansyah", 22222, "XII TOI", "https://web-smkn4.vercel.app/_nuxt/kepsek.CH_tLClX.png", ""},
}

// -------------------- DATA JURUSAN --------------------



var dataJurusan = []Jurusan{
	{"RPL", "Pengembangan Perangkat Lunak dan Gim", "https://web-smkn4.vercel.app/_nuxt/pplg.DhbRSnK2.png", ""},
	{"TJKT", "Teknik Jaringan Komputer dan Telekomunikasi", "https://web-smkn4.vercel.app/_nuxt/tjkt.XeO8V4_I.png", ""},
	{"TSM", "Teknik Sepeda Motor", "https://web-smkn4.vercel.app/_nuxt/tbsm.5YZNeyvV.png", ""},
	{"DKV", "Desain Komunikasi Visual", "https://web-smkn4.vercel.app/_nuxt/dkv.Btdc-HP2.png", ""},
	{"TOI", "Teknik Otomasi Industri", "https://web-smkn4.vercel.app/_nuxt/toi.BFD6ZBmB.png", ""},
}


func main() {
	http.HandleFunc("/", handlerIndex)
	http.HandleFunc("/index", handlerIndex)

	addres := "localhost:80"
	fmt.Printf("Server Started at %s\n", addres)
	err := http.ListenAndServe(addres, nil)
	if err != nil {
		fmt.Println(err.Error())
	}
}
