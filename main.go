package main

import (
	"encoding/json"
	"fmt"
	"github.com/gorilla/mux"
	_ "go/ast"
	_ "go/types"
	"log"
	"net/http"
	"os"
)

func main() {
	var removesBob = "Bob_5352_21"
	var stripped = removeBob(removesBob)

	fmt.Println("Str" + stripped)

	//r.HandleFunc("/books/{title}", CreateBook).Methods("POST")
	//r.HandleFunc("/books/{title}", ReadBook).Methods("GET")
	//r.HandleFunc("/books/{title}", UpdateBook).Methods("PUT")
	//r.HandleFunc("/books/{title}", DeleteBook).Methods("DELETE")

	router := mux.NewRouter()
	router.HandleFunc("/", indexHandler)
	router.HandleFunc("/api", apiHandler).Methods("GET")
	router.HandleFunc("/search", imageHandler).Methods("POST")
	router.HandleFunc("/api/products", productHandler)
	router.HandleFunc("/api/ecwid", ecwidHandler)
	router.HandleFunc("/api/magento", magentoHandler)
	router.HandleFunc("/api/{name}", apiHandler)
	router.HandleFunc("/api/{name}/{id}", apiHandler)
	router.HandleFunc("/api/{product}/{id}/{name}", productsHandler)
	router.HandleFunc("/api/{product}/{id}/{name}/{price}", productsHandler)
	router.HandleFunc("/api/{product}/{id}/{name}/{price}/{quantity}", productsHandler)
	router.HandleFunc("/api/{product}/{id}/{name}/{price}/{quantity}/{description}", productsHandler)
	router.HandleFunc("/api/{product}/{id}/{name}/{price}/{quantity}/{description}/{image}", productsHandler)
	router.HandleFunc("/api/{product}/{id}/{name}/{price}/{quantity}/{description}/{image}/{category}", productsHandler)
	router.HandleFunc("/api/{product}/{id}/{name}/{price}/{quantity}/{description}/{image}/{category}/{tags}", productsHandler)
	router.HandleFunc("/api/{product}/{id}/{name}/{price}/{quantity}/{description}/{image}/{category}/{tags}/{date}", productsHandler)

	//onlines stores suitable routes

	http.Handle("/", router)
	port := lookOut()

	log.Printf("Listening on port %s", port)
	log.Printf("Open http://localhost:%s in the browser", port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%s", port), nil))

}

// This function displays the index page
func lookOut() string {

	port := os.Getenv("PORT")
	if port == "" {
		port = "8085"
		log.Printf("Defaulting to port %s", port)
	}
	return port
}

func displayRonSwanson() string {
	var ron RonSwan
	err := json.Unmarshal([]byte(ronSwanson()), &ron)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(ron.Quote)
	var hisQuote = "Ron Swanson: " + ron.Quote

	return hisQuote
}
