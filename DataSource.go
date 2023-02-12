package main

import (
	"database/sql"
	"fmt"
)

func connectDB() {
	db, err := sql.Open("mysql", "root:root@tcp(127.0.0.1:8889)/gundo")
	if err != nil {
		panic(err.Error())
	}
	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {
		}
	}(db)
	fmt.Println("Success!")
}
