package main

import (
	"fmt"
	"net"
)

func main() {

	fmt.Println("Este es el servidor - Computadora A")
	fmt.Println("Esperando conexion...")

	listener, _ := net.Listen("tcp", "localhost:9000") //**

	for {
		conn, _ := listener.Accept() //**
		fmt.Println("Conexion aceptada")

		//LEER EL NOMBRE DEL CLIENTE
		buffer := make([]byte, 1024) //**
		n, _ := conn.Read(buffer)    //**
		nombre := string(buffer[:n])
		fmt.Println("Nombre recibido:", nombre)

		//ENVIAR SALUDO AL CLIENTE
		respuesta := "Hola " + nombre + ", bienvenido al servidor!\n"
		conn.Write([]byte(respuesta)) //**
		fmt.Println("Saludo enviado")
		conn.Close() //**
		fmt.Println("Conexion cerrada")
	}
}
