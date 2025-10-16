//4to ejercicio

// BUCLES EN GO
// Clasico for

package main

import "fmt"

func main() {

	for i := 1; i <= 10; i++ {
		fmt.Println("Numero:", i)
	}

	//TABLA DE MULTIPLICAR
	numero := 2
	for i := 1; i <= 10; i++ {
		fmt.Printf("%d x %d = %d\n", numero, i, numero*i)
	}
}
