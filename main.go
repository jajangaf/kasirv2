package main

import (
	"fmt"
	"kasirv2/models"
	"kasirv2/services"
	"kasirv2/utils"
)

func main() {
	produkList := []models.Produk{
		{ID: 1, Nama: "Indomie Goreng", Harga: 3500, Stok: 10},
		{ID: 2, Nama: "Kopi Kapal Api", Harga: 2000, Stok: 15},
		{ID: 3, Nama: "Susu Ultramilk", Harga: 8000, Stok: 5},
		{ID: 4, Nama: "Teh Botol", Harga: 5000, Stok: 8},
	}

	utils.Garis()
	fmt.Println("🧾 SISTEM KASIR MINI v3")
	utils.Garis()

	var transaksiList []models.Transaksi
	totalBelanja := 0

	for {
		services.TampilkanProduk(produkList)
		fmt.Print("\nPilih ID produk (0 untuk selesai): ")
		var id int
		fmt.Scan(&id)

		if id == 0 {
			break
		}

		produk := services.CariProdukByID(produkList, id)
		if produk == nil {
			fmt.Println("❌ Produk tidak ditemukan.")
			continue
		}

		fmt.Printf("Masukkan jumlah beli (%s): ", produk.Nama)
		var jumlah int
		fmt.Scan(&jumlah)

		if jumlah > produk.Stok {
			fmt.Println("❌ Stok tidak cukup.")
			continue
		}

		subTotal := services.HitungTotal(*produk, jumlah)
		totalBelanja += subTotal

		services.KurangiStok(produk, jumlah)
		transaksiList = append(transaksiList, models.Transaksi{
			ProdukNama: produk.Nama,
			Jumlah:     jumlah,
			SubTotal:   subTotal,
		})

		fmt.Printf("Subtotal: Rp%d\n\n", subTotal)
	}

	utils.Garis()
	diskon, grandTotal := services.HitungDiskon(totalBelanja)
	fmt.Printf("💰 Total Belanja : Rp%d\n", totalBelanja)
	fmt.Printf("💸 Diskon        : Rp%d\n", diskon)
	fmt.Printf("🧮 Grand Total   : Rp%d\n", grandTotal)
	utils.Garis()

	services.CetakStruk(transaksiList, totalBelanja, diskon, grandTotal)
}
