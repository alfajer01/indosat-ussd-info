package main

import (
	"fmt"
)

type DataPelangganLayanan struct {
	NomorPelanggan string
	KuotaUtama     float64
	MasaAktif      string
	Poin           int
	Status         string
}

// Simulasi isi data store
var dataPelangganLayanan = []DataPelangganLayanan{
	{"081234567890", 5.5, "31-10-2025", 120, "Aktif"},
	{"081298765432", 1.2, "15-11-2025", 80, "Aktif"},
	{"085612345678", 0.0, "25-10-2025", 200, "Nonaktif"},
}

func main() {
	fmt.Println("=== Sistem Layanan Info Indosat ===")
	fmt.Print("Masukkan kode USSD (*888*22#): ")
	var kodeUSSD string
	fmt.Scanln(&kodeUSSD)

	if kodeUSSD != "*888*22#" {
		fmt.Println("Permintaan invalid. Silakan coba lagi.")
		return
	}

	fmt.Println("\nMenu Info & Bantuan:")
	fmt.Println("1. IMPOIN")
	fmt.Println("2. Cek Kuota")
	fmt.Println("0. Keluar")
	fmt.Print("Pilih menu: ")

	var menuPilihan int
	fmt.Scan(&menuPilihan)

	if menuPilihan == 2 {
		prosesCekKuota()
	} else if menuPilihan == 1 {
		fmt.Println("Menu IMPOIN belum diimplementasikan.")
	} else {
		fmt.Println("Menu tidak dikenali.")
	}
}

// IMPLEMENTASI PSPEC: P3 - Proses Cek Kuota
func prosesCekKuota() {
	// fmt.Println("\nBEGIN PROCESS CEK KUOTA")

	// READ nomor_pelanggan FROM input_pengguna
	var nomorPelanggan string
	fmt.Print("Masukkan Nomor Pelanggan: ")
	fmt.Scan(&nomorPelanggan)

	// SEARCH Data_Pelanggan_&_Layanan
	recordDitemukan := false
	for _, record := range dataPelangganLayanan {
		if record.NomorPelanggan == nomorPelanggan {
			recordDitemukan = true

			// COMPUTE sisa_kuota dan masa_aktif
			sisaKuota := record.KuotaUtama
			masaAktif := record.MasaAktif

			// DISPLAY hasil
			fmt.Println("\n=== HASIL INFORMASI KUOTA ===")
			fmt.Println("Nomor Pelanggan :", record.NomorPelanggan)
			fmt.Printf("Sisa Kuota Utama : %.2f GB\n", sisaKuota)
			fmt.Println("Berlaku sampai   :", masaAktif)
			fmt.Println("Status           :", record.Status)
			break
		}
	}

	if !recordDitemukan {
		fmt.Println("Data pelanggan tidak ditemukan.")
	}

	// fmt.Println("END PROCESS CEK KUOTA")
}
