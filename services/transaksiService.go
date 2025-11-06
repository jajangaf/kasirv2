package services

import (
	"fmt"
	"os"
	"time"

	"kasirv2/models"
	"kasirv2/utils"
)

func HitungDiskon(total int) (int, int) {
	var diskon int
	if total >= 50000 {
		diskon = total * 10 / 100
	}
	return diskon, total - diskon
}

func CetakStruk(transaksi []models.Transaksi, total, diskon, grandTotal int) {
	tanggal := time.Now().Format("02-01-2006 15:04:05")
	file, err := os.Create("struk.txt")
	if err != nil {
		fmt.Println("Gagal menyimpan struk:", err)
	}
	defer file.Close()

	fmt.Fprintln(file, "==========================")
	fmt.Fprintln(file, "Struk Pembelian Mini Kasir")
	fmt.Fprintln(file, "Tanggal:", tanggal)
	fmt.Fprintln(file, "===========================")

	for _, t := range transaksi {
		fmt.Fprintf(file, "%-15s x%d\tRp%d\n", t.ProdukNama, t.Jumlah, t.SubTotal)
	}

	fmt.Fprintln(file, "===========================")
	fmt.Fprintf(file, "Total: Rp%d\n", total)
	fmt.Fprintf(file, "Diskon: Rp%d\n", diskon)
	fmt.Fprintf(file, "Grand Total: Rp%d\n", grandTotal)
	fmt.Fprintln(file, "===========================")
	fmt.Fprintln(file, "Terima Kasih sudah berbelanja")

	fmt.Println("Struk berhasil disimpan ke 'struk.txt'")
	utils.Garis()
}
