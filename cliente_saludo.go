package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

func main() {

	fmt.Println("Este es el cliente - Computadora B")

	//PEDIR NOMBRE AL USUARIO
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Ingrese su nombre: ")
	nombre, _ := reader.ReadString('\n')
	nombre = strings.TrimSpace(nombre)

	//CONECTARSE AL SERVIDOR
	fmt.Println("Conectando al servidor...")
	conn, err := net.Dial("tcp", "localhost:9000") //**
	if err != nil {
		fmt.Println("Error al conectar:", err)
		return
	}

	//ENVIAR NOMBRE AL SERVIDOR
	fmt.Println("Enviando nombre al servidor...")
	conn.Write([]byte(nombre))

	//RECIBIR SALUDO DEL SERVIDOR
	buffer := make([]byte, 1024) //**
	n, _ := conn.Read(buffer)    //**
	respuesta := string(buffer[:n])
	fmt.Println("Respuesta del servidor:", respuesta)

	conn.Close()
}
