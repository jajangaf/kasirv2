package main

import (
	"fmt"
	"kasirv2/models"
	"kasirv2/services"
	"kasirv2/utils"
)

func main() {
	produkList := []models.Produk{
		{ID: 1, Nama: "Indomie Goreng", Harga: 2500, Stok: 11},
		{ID: 2, Nama: "Kopi Kapal Api", Harga: 1000, Stok: 20},
		{ID: 3, Nama: "Susu Ultramilk", Harga: 8000, Stok: 7},
	}

	utils.Garis()
	fmt.Println("Sistem Kasir Mini")
	utils.Garis()

	totalBelanja := 0

	for {
		services.TampilkanProduk(produkList)
		fmt.Print("\nPilih Id produk (0 untuk selesai): ")
		var id int
		fmt.Scan(&id)

		if id == 0 {
			break
		}

		produk := services.CariProdukByID(produkList, id)
		if produk == nil {
			fmt.Println("Produk tidak ditemukan.")
			continue
		}

		fmt.Printf("Masukan jumlah beli (%s): ", produk.Nama)
		var jumlah int
		fmt.Scan(&jumlah)

		if jumlah > produk.Stok {
			fmt.Println("Stok tidak cukup")
			continue
		}

		subTotal := services.HitungTotal(*produk, jumlah)
		totalBelanja += subTotal

		services.KurangiStok(produk, jumlah)
		fmt.Printf("Subtotal: Rp%d\n\n", subTotal)
	}

	utils.Garis()
	fmt.Printf("Total belanja: Rp%d\n", totalBelanja)
	utils.Garis()
	fmt.Println("Terima Kasih sudah berbelanja")
}
