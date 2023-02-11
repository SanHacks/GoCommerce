package main

import "database/sql"

// Mysql Database Connector
func startDB() (*sql.DB, error) {
	db, setup := sql.Open("mysql", "root:root@tcp(127.0.0.1:8889)/goweb")
	return db, setup
}
