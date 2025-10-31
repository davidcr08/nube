package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("===================================")
	fmt.Println("     Sistema de conexión Go DB     ")
	fmt.Println("===================================")
	fmt.Println("Seleccione la base de datos:")
	fmt.Println("1. MariaDB")
	fmt.Println("2. MongoDB")
	fmt.Print("Opción: ")

	opcion, _, _ := reader.ReadLine()

	switch string(opcion) {
	case "1":
		fmt.Println("Conectando a MariaDB...")
		ConectarMariaDB()
	case "2":
		fmt.Println("Conectando a MongoDB...")
		ConectarMongoDB()
	default:
		fmt.Println("Opción no válida.")
	}
}
