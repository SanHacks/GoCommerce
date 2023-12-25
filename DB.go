package main

import "database/sql"

// Mysql Database Connector
func startDB() (*sql.DB, error) {
	const dataSourceName = "root:gundo@tcp(127.0.0.1:3307)/goweb"
	db, setup := sql.Open("mysql", dataSourceName)
	return db, setup
}
