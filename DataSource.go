package main

import (
	"database/sql"
)

func connectDB() {
	db, err := sql.Open("mysql", "root:gundo@tcp(127.0.0.1:3307)/gundo")
	if err != nil {
		panic(err.Error())
	}
	defer func(db *sql.DB) {
		err := db.Close()
		if err != nil {
		}
	}(db)
}
