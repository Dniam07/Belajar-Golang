package validation

import (
	"fmt";
)

func StoreValidation(uangPembeli int32) string{
	var (hargaBarang int32; sum int32; text string);
	hargaBarang = 15000
	sum = uangPembeli - hargaBarang

	if hargaBarang >= uangPembeli {
		text = "[SISTEM] Uang Anda tidak cukup untuk membeli barang ini."
		return text
		}else{
		text = "[SISTEM] Transaksi berhasil, uang kembalian Anda : " + fmt.Sprint(sum)
		return text
	}
}