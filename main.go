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
	platfomrRouter(router)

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
