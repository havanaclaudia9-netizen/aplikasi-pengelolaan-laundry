package main

import "fmt"

func main() {
	var nama, opsi, labelPakaian, labelLayanan string
	var menu, jenisPakaian, jenisLayanan, jumlahTransaksi int
	var berat, tarifDasar, biayaLayanan, biayaTambahan float64
	var subtotal, diskon, totalBayar, totalPendapatan float64
	var antarJemput, parfumEkstra bool

	fmt.Println("=== APLIKASI PENGELOLAAN LAUNDRY BERSIH KILAT ===")

	for menu != 3 {
		fmt.Println("\n--- MENU UTAMA ---")
		fmt.Println("1. Tambah Transaksi | 2. Lihat Ringkasan | 3. Keluar")
		fmt.Print("Pilih menu (1-3): ")
		for _, err := fmt.Scanln(&menu); err != nil || menu < 1 || menu > 3; _, err = fmt.Scanln(&menu) {
			var buang string
			fmt.Scanln(&buang)
			fmt.Print("[Error] Masukkan angka 1-3: ")
		}

		if menu == 1 {
			fmt.Printf("\n--- Transaksi Ke-%d ---\n", jumlahTransaksi+1)

			fmt.Print("Nama Pelanggan (tanpa spasi): ")
			for _, err := fmt.Scanln(&nama); err != nil || nama == ""; _, err = fmt.Scanln(&nama) {
				fmt.Print("[Error] Nama tidak boleh kosong: ")
			}

			fmt.Println("\nKategori Cucian: 1. Kiloan (7rb/kg) | 2. Bed Cover (15rb/lbr) | 3. Jas/Khusus (20rb/lbr)")
			fmt.Print("Pilih kategori (1-3): ")
			for _, err := fmt.Scanln(&jenisPakaian); err != nil || jenisPakaian < 1 || jenisPakaian > 3; _, err = fmt.Scanln(&jenisPakaian) {
				var buang string
				fmt.Scanln(&buang)
				fmt.Print("[Error] Masukkan angka 1-3: ")
			}

			if jenisPakaian == 1 {
				fmt.Print("Berat cucian dalam kg (contoh 1.5): ")
			} else {
				fmt.Print("Jumlah lembar: ")
			}
			for _, err := fmt.Scanln(&berat); err != nil || berat <= 0; _, err = fmt.Scanln(&berat) {
				var buang string
				fmt.Scanln(&buang)
				fmt.Print("[Error] Harus lebih dari 0: ")
			}

			switch jenisPakaian {
			case 1:
				labelPakaian, tarifDasar = "Pakaian Harian (Kiloan)", berat*7000
			case 2:
				labelPakaian, tarifDasar = "Bed Cover / Selimut", berat*15000
			case 3:
				labelPakaian, tarifDasar = "Jas / Kebaya / Khusus", berat*20000
			}

			fmt.Println("\nKecepatan Layanan: 1. Reguler (Normal) | 2. Ekspres (+50%) | 3. Kilat (+100%)")
			fmt.Print("Pilih layanan (1-3): ")
			for _, err := fmt.Scanln(&jenisLayanan); err != nil || jenisLayanan < 1 || jenisLayanan > 3; _, err = fmt.Scanln(&jenisLayanan) {
				var buang string
				fmt.Scanln(&buang)
				fmt.Print("[Error] Masukkan angka 1-3: ")
			}

			switch jenisLayanan {
			case 1:
				labelLayanan, biayaLayanan = "Reguler (2-3 Hari)", 0
			case 2:
				labelLayanan, biayaLayanan = "Ekspres (1 Hari)", tarifDasar*0.50
			case 3:
				labelLayanan, biayaLayanan = "Kilat (6 Jam)", tarifDasar*1.00
			}

			biayaTambahan, antarJemput, parfumEkstra = 0, false, false

			fmt.Print("\nAntar-Jemput +Rp 10.000? (y/n): ")
			for fmt.Scanln(&opsi); opsi != "y" && opsi != "Y" && opsi != "n" && opsi != "N"; fmt.Scanln(&opsi) {
				fmt.Print("[Error] Ketik 'y' atau 'n': ")
			}
			if opsi == "y" || opsi == "Y" {
				antarJemput = true
				biayaTambahan += 10000
			}

			fmt.Print("Parfum Ekstra +Rp 5.000? (y/n): ")
			for fmt.Scanln(&opsi); opsi != "y" && opsi != "Y" && opsi != "n" && opsi != "N"; fmt.Scanln(&opsi) {
				fmt.Print("[Error] Ketik 'y' atau 'n': ")
			}
			if opsi == "y" || opsi == "Y" {
				parfumEkstra = true
				biayaTambahan += 5000
			}

			subtotal = tarifDasar + biayaLayanan + biayaTambahan
			diskon = 0
			if jenisPakaian == 1 {
				if berat >= 10 {
					diskon = subtotal * 0.10
				}
			}

			totalBayar = subtotal - diskon
			jumlahTransaksi++
			totalPendapatan += totalBayar

			fmt.Println("\n================ STRUK LAUNDRY ================")
			fmt.Printf("Pelanggan   : %s\n", nama)
			fmt.Printf("Cucian      : %s (%.2f kg/lbr)\n", labelPakaian, berat)
			fmt.Printf("Layanan     : %s\n", labelLayanan)
			fmt.Printf("Tambahan    : Antar-Jemput (%t) | Parfum (%t)\n", antarJemput, parfumEkstra)
			fmt.Printf("Subtotal    : Rp %.0f | Diskon: -Rp %.0f\n", subtotal, diskon)
			fmt.Printf("TOTAL BAYAR : Rp %.0f\n", totalBayar)
			fmt.Println("===============================================")

		} else if menu == 2 {
			fmt.Println("\n============= RINGKASAN TRANSAKSI =============")
			fmt.Printf("Total Transaksi  : %d transaksi\n", jumlahTransaksi)
			fmt.Printf("Total Pendapatan : Rp %.0f\n", totalPendapatan)
			fmt.Println("===============================================")
		}
	}

	fmt.Println("\nTerima kasih telah menggunakan Aplikasi Pengelolaan Laundry!")
}
