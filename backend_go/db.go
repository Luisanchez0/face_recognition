package main

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
)

func conectarDB() (*sql.DB, error) {

	dsn := "root:luismanuel08@tcp(localhost:3306)/face_recognition"

	db, err := sql.Open("mysql", dsn)

	if err != nil {
		return nil, err
	}

	err = db.Ping()

	if err != nil {
		return nil, err
	}

	fmt.Println("Conectado a MySQL")

	return db, nil
}
