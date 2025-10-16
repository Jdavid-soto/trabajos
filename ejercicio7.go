// ejemplo de programa local

package main

import "fmt"

func main() {
	nombre := "David"
	saludo := saludar(nombre)
	fmt.Println(saludo)

}
func saludar(nombre string) string {
	return "bienvenido a sistemas distribuidos " + nombre

}
