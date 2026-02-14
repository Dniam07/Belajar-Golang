package validation

import (
	"fmt";
)

func Fever() string{
	var suhu float64
	fmt.Println("Masukkan input suhu : ")
	fmt.Scan(&suhu)
	if suhu >= 37.5 {
		text := "Anda mengalami demam."
		return text
	} else {
		text := "Suhu Anda normal."
		return text
	}
}