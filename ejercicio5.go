//5to Ejercicio

package main

import "fmt"

func main() {

	// BUCLE WHILE
	contador := 0

	for contador < 10 {
		fmt.Println("COntador:", contador)
		contador++
	}

	//FOR INFINITO CON BREAK
	contador2 := 0

	for {
		if contador2 >= 10 {
			break
		}
		fmt.Println("Contador2:", contador2)
		contador2++
	}
}
