package main

import (

	"fmt";
	"belajar-golang/validation"
)

func main() {
	var (uangPembeli int32 ; inputPembeli int32);
	uangPembeli = 15000
	fmt.Println("Harga Barang : "+  fmt.Sprint(uangPembeli))
	fmt.Println("Uang pembeli : ")
	fmt.Scan(&inputPembeli)
	uangPembeli = inputPembeli
	result := validation.StoreValidation(uangPembeli)
	fmt.Println(result)
}
