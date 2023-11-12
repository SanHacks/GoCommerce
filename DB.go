package main

import "database/sql"

// Mysql Database Connector
func startDB() (*sql.DB, error) {
	db, setup := startDB()
	return db, setup
}
