package main

import (
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
	_ "go/ast"
	_ "go/types"
	"log"
	"net/http"
	"os"
)

func main() {
	//testUtils()
	router := mux.NewRouter()
	platfomrRouter(router)
	fs := http.FileServer(http.Dir("frontend/css/"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	//TEMPLATES FOR THE FRONTEND
	//TODO:: ADD TEMPLATES HERE
	tmpl, platform, products, inventory, integration, searchEngine, product := templates()

	templateHandler(tmpl, platform, products, inventory, integration, searchEngine, product)

	http.Handle("/", router)
	port := openPort()

	log.Printf("Listening on port %s", port)
	log.Printf("🚀🚀🚀🚀Gundo🚀🚀🚀🚀")
	log.Printf("Open http://localhost:%s in the browser", port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%s", port), nil))

}

// Opens Up The Port 8085, although it can get changed by the PORT env variable
func openPort() string {

	port := os.Getenv("PORT")
	if port == "" {
		port = "8085"
		log.Printf("Enojy! %s", port)
	}

	return port
}
