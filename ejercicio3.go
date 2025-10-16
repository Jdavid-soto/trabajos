package main

import "fmt"

func main() {

	//definicio de variable corta
	nombre := "Miky"

	//definicion de variable con var
	var apellido string = "Mouse"

	//esta es la forma de declarar multiples variables
	var (
		peso   = 78
		talla  = 170
		estado = true
	)

	//tipos de variables
	var edad int = 23
	var temperatura float64 = 20.5
	var aprobado bool = true

	fmt.Println(nombre, apellido, peso, talla, estado)
	fmt.Println(edad, temperatura, aprobado)

}
