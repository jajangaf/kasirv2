package services

import (
	"fmt"
	"kasirv2/models"
)

func TampilkanProduk(produkList []models.Produk) {
	fmt.Println("Daftar Produk")
	for _, p := range produkList {
		fmt.Printf("[%d] %-20s Rp%d (Stok: %d)\n", p.ID, p.Nama, p.Harga, p.Stok)
	}
}

func CariProdukByID(produkList []models.Produk, id int) *models.Produk {
	for i := range produkList {
		if produkList[i].ID == id {
			return &produkList[i]
		}
	}
	return nil
}

func HitungTotal(p models.Produk, jumlah int) int {
	return p.Harga * jumlah
}

func KurangiStok(p *models.Produk, jumlah int) {
	if jumlah > p.Stok {
		fmt.Println("Stok tidak cukup")
		return
	}
	p.Stok -= jumlah
	fmt.Printf("%s terjual %d pcs. Sisa stok: %d\n", p.Nama, jumlah, p.Stok)
}
