package main

import (
	"database/sql"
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
	testDB()
	//testUtils()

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

func testDB() {
	db, err := sql.Open("mysql", "root:root@tcp(127.0.0.1:8889)/gundo")
	if err != nil {
		panic(err.Error())
	}
	defer db.Close()
	fmt.Println("Success!")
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
