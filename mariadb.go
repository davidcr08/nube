package main

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

func ConectarMariaDB() {
	dsn := "root:12345@tcp(127.0.0.1:3306)/prueba"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		fmt.Println("❌ Error al conectar a MariaDB:", err)
		return
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		fmt.Println("❌ No se pudo hacer ping a MariaDB:", err)
		return
	}

	fmt.Println("✅ Conexión a MariaDB exitosa.")
}
