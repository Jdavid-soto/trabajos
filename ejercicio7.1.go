package main

import "fmt"

func main() {
	var nombre string
	fmt.Println("ingrese su nombre: ")
	fmt.Scanln(&nombre)
	saludo := saludar(nombre)
	fmt.Print(saludo)
}
func saludar(nombre string) string {
	return "bienvenido a sistemas distribuidos " + nombre

}
