package main

import (
	"log"
	"net/http"
)

// WixLogger
// Log wix auth request info
func WixLogger(r *http.Request) {
	log.Println("Wix Auth")
	log.Println(r.URL.Query())
	log.Println(r.URL.Query().Get("code"))
	log.Println(r.URL.Query().Get("state"))
}
