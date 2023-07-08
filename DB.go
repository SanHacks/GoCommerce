package main

import "database/sql"

// Mysql Database Connector
func startDB() (*sql.DB, error) {
	db, setup := sql.Open("mysql", "root:gundo@tcp(127.0.0.1:3307)/goweb")
	return db, setup
}
