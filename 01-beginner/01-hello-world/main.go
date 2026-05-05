// Program Go pertama. Setiap program Go terdiri dari:
// 1. Package declaration — wajib ada, "main" artinya program yang bisa dieksekusi
// 2. Import — mengimpor package yang dibutuhkan
// 3. func main() — titik masuk program, dieksekusi pertama kali
package main

import "fmt"

func main() {
	fmt.Println("Halo, Dunia!")

	// fmt.Printf memungkinkan format string seperti C
	fmt.Printf("Belajar Go versi: %s\n", "1.22")

	// fmt.Print tanpa newline otomatis
	fmt.Print("Go adalah bahasa ")
	fmt.Print("yang compiled dan statically typed.\n")
}
