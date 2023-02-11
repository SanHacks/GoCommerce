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
	tmpl, platform, products, inventory, integration, searchEngine := templates()

	templateHandler(tmpl, platform, products, inventory, integration, searchEngine)

	http.Handle("/", router)
	port := lookOut()

	log.Printf("Listening on port %s", port)
	log.Printf("🚀🚀🚀🚀Gundo🚀🚀🚀🚀")
	log.Printf("Open http://localhost:%s in the browser", port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%s", port), nil))

}

// This function displays the index page
func lookOut() string {

	port := os.Getenv("PORT")
	if port == "" {
		port = "8085"
		log.Printf("Enojy! %s", port)
	}
	return port
}
